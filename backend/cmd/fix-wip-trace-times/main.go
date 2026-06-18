package main

import (
	"fmt"
	"log"

	"erp-new/backend/config"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/models"
)

func main() {
	v := core.InitViper()
	var cfg config.Config
	if err := v.Unmarshal(&cfg); err != nil {
		log.Fatalf("failed to load config: %v", err)
	}
	global.Cfg = &cfg
	core.InitDB(&cfg.Database)

	result := global.DB.Model(&models.WipTrace{}).
		Where("trace_type = ?", "stocktake").
		Updates(map[string]any{
			"operate_at": global.DB.Model(&models.WipStocktake{}).
				Select("stocktake_date").
				Where("stocktake_no = wip_traces.biz_no"),
		})
	if result.Error != nil {
		log.Fatalf("failed to fix wip trace times: %v", result.Error)
	}

	fmt.Printf("fixed %d wip trace rows\n", result.RowsAffected)
}
