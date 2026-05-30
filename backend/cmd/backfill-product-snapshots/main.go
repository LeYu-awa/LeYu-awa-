package main

import (
	"erp-new/backend/config"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"fmt"
)

func main() {
	fmt.Println("Starting product snapshot backfill...")

	v := core.InitViper()
	var cfg config.Config
	if err := v.Unmarshal(&cfg); err != nil {
		panic(fmt.Errorf("failed to unmarshal config: %w", err))
	}
	global.Cfg = &cfg

	global.Log = core.InitZap(&cfg.Log)
	defer global.Log.Sync()

	db := core.InitDB(&cfg.Database)

	inboundSQL := `
UPDATE product_stock_ins psi
LEFT JOIN production_orders po
  ON po.production_no = psi.production_no
  AND po.deleted_at IS NULL
LEFT JOIN customers c
  ON c.customer_id = po.customer_id
  AND c.deleted_at IS NULL
LEFT JOIN products p
  ON p.product_id = COALESCE(NULLIF(psi.product_id, 0), po.product_id)
  AND p.deleted_at IS NULL
SET
  psi.purchase_order_no = CASE
    WHEN TRIM(COALESCE(psi.purchase_order_no, '')) = ''
      OR TRIM(psi.purchase_order_no) = TRIM(COALESCE(psi.product_type, ''))
      OR TRIM(psi.purchase_order_no) = TRIM(COALESCE(psi.material_name, ''))
      OR TRIM(psi.purchase_order_no) = TRIM(COALESCE(psi.product_code, ''))
    THEN COALESCE(NULLIF(po.customer_order_no, ''), psi.purchase_order_no)
    ELSE psi.purchase_order_no
  END,
  psi.customer_code = CASE
    WHEN TRIM(COALESCE(psi.customer_code, '')) = ''
    THEN COALESCE(NULLIF(c.customer_code, ''), psi.customer_code)
    ELSE psi.customer_code
  END,
  psi.product_code = CASE
    WHEN (
      TRIM(COALESCE(psi.product_code, '')) = ''
      OR TRIM(psi.product_code) = TRIM(COALESCE(psi.purchase_order_no, ''))
      OR TRIM(psi.product_code) = TRIM(COALESCE(po.customer_order_no, ''))
      OR TRIM(psi.product_code) = TRIM(COALESCE(psi.product_type, ''))
    )
    THEN COALESCE(NULLIF(p.product_code, ''), psi.product_code)
    ELSE psi.product_code
  END,
  psi.product_type = CASE
    WHEN TRIM(COALESCE(psi.product_type, '')) = ''
    THEN COALESCE(NULLIF(po.product_type, ''), NULLIF(p.product_type, ''), psi.product_type)
    ELSE psi.product_type
  END
WHERE psi.deleted_at IS NULL;
`

	outboundSQL := `
UPDATE product_stock_outs pso
LEFT JOIN product_stock_ins psi
  ON psi.stock_in_id = pso.stock_in_id
  AND psi.deleted_at IS NULL
LEFT JOIN production_orders po
  ON po.production_no = COALESCE(NULLIF(pso.production_no, ''), psi.production_no)
  AND po.deleted_at IS NULL
LEFT JOIN customers c
  ON c.customer_id = po.customer_id
  AND c.deleted_at IS NULL
LEFT JOIN products p
  ON p.product_id = COALESCE(NULLIF(pso.product_id, 0), NULLIF(psi.product_id, 0), po.product_id)
  AND p.deleted_at IS NULL
SET
  pso.purchase_order_no = CASE
    WHEN TRIM(COALESCE(pso.purchase_order_no, '')) = ''
      OR TRIM(pso.purchase_order_no) = TRIM(COALESCE(pso.product_type, ''))
      OR TRIM(pso.purchase_order_no) = TRIM(COALESCE(pso.material_name, ''))
      OR TRIM(pso.purchase_order_no) = TRIM(COALESCE(pso.product_code, ''))
    THEN COALESCE(NULLIF(psi.purchase_order_no, ''), NULLIF(po.customer_order_no, ''), pso.purchase_order_no)
    ELSE pso.purchase_order_no
  END,
  pso.customer_code = CASE
    WHEN TRIM(COALESCE(pso.customer_code, '')) = ''
      OR TRIM(pso.customer_code) = TRIM(COALESCE(po.customer_material_no, ''))
    THEN COALESCE(NULLIF(c.customer_code, ''), NULLIF(psi.customer_code, ''), pso.customer_code)
    ELSE pso.customer_code
  END,
  pso.product_code = CASE
    WHEN (
      TRIM(COALESCE(pso.product_code, '')) = ''
      OR TRIM(pso.product_code) = TRIM(COALESCE(pso.purchase_order_no, ''))
      OR TRIM(pso.product_code) = TRIM(COALESCE(po.customer_order_no, ''))
      OR TRIM(pso.product_code) = TRIM(COALESCE(pso.product_type, ''))
    )
    THEN COALESCE(NULLIF(psi.product_code, ''), NULLIF(p.product_code, ''), pso.product_code)
    ELSE pso.product_code
  END,
  pso.material_code = CASE
    WHEN TRIM(COALESCE(pso.material_code, '')) = ''
      OR TRIM(pso.material_code) = TRIM(COALESCE(pso.purchase_order_no, ''))
      OR TRIM(pso.material_code) = TRIM(COALESCE(pso.product_type, ''))
    THEN COALESCE(NULLIF(psi.product_code, ''), NULLIF(p.product_code, ''), pso.material_code)
    ELSE pso.material_code
  END,
  pso.product_type = CASE
    WHEN TRIM(COALESCE(pso.product_type, '')) = ''
    THEN COALESCE(NULLIF(psi.product_type, ''), NULLIF(po.product_type, ''), NULLIF(p.product_type, ''), pso.product_type)
    ELSE pso.product_type
  END
WHERE pso.deleted_at IS NULL;
`

	tx := db.Begin()
	if tx.Error != nil {
		panic(tx.Error)
	}

	inboundResult := tx.Exec(inboundSQL)
	if inboundResult.Error != nil {
		tx.Rollback()
		panic(inboundResult.Error)
	}

	outboundResult := tx.Exec(outboundSQL)
	if outboundResult.Error != nil {
		tx.Rollback()
		panic(outboundResult.Error)
	}

	if err := tx.Commit().Error; err != nil {
		panic(err)
	}

	fmt.Printf("Backfill completed. product_stock_ins affected: %d, product_stock_outs affected: %d\n", inboundResult.RowsAffected, outboundResult.RowsAffected)
}
