package main

import (
	"erp-new/backend/config"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("Starting to generate test data...")

	// 初始化配置和数据库连接
	v := core.InitViper()
	var cfg config.Config
	if err := v.Unmarshal(&cfg); err != nil {
		panic(fmt.Errorf("failed to unmarshal config: %w", err))
	}
	global.Cfg = &cfg

	global.Log = core.InitZap(&cfg.Log)
	defer global.Log.Sync()

	db := core.InitDB(&cfg.Database)

	// 设置随机数种子
	rand.Seed(time.Now().UnixNano())

	// 1. 创建客户
	customerData := []models.Customer{
		{CustomerName: "华为技术有限公司", CustomerCode: "HW-001", ContactPerson: "张总", ContactPhone: "13800000001"},
		{CustomerName: "大疆创新科技有限公司", CustomerCode: "DJI-002", ContactPerson: "李总", ContactPhone: "13800000002"},
		{CustomerName: "比亚迪股份有限公司", CustomerCode: "BYD-003", ContactPerson: "王总", ContactPhone: "13800000003"},
	}
	var customers []models.Customer
	for _, c := range customerData {
		var existing models.Customer
		err := db.Where("customer_code = ?", c.CustomerCode).First(&existing).Error
		if err != nil { // 如果找不到，则创建
			db.Create(&c)
			customers = append(customers, c)
		} else {
			customers = append(customers, existing)
		}
	}
	fmt.Printf("✓ 成功确保存在 %d 个测试客户\n", len(customers))

	// 2. 创建产品
	productData := []models.Product{
		{ProductName: "不锈钢法兰", ProductCode: "FLG-304", Specification: "DN50 PN16", ProductType: "管件"},
		{ProductName: "精密齿轮", ProductCode: "GEAR-M2", Specification: "M2 Z30", ProductType: "传动件"},
		{ProductName: "定制深沟球轴承", ProductCode: "BRG-6204", Specification: "6204-2RS", ProductType: "轴承"},
		{ProductName: "六角螺栓", ProductCode: "BOLT-M10", Specification: "M10*50", ProductType: "紧固件"},
		{ProductName: "高压密封垫片", ProductCode: "GSK-PTFE", Specification: "DN100 PTFE", ProductType: "密封件"},
	}
	var products []models.Product
	for _, p := range productData {
		var existing models.Product
		err := db.Where("product_code = ?", p.ProductCode).First(&existing).Error
		if err != nil {
			db.Create(&p)
			products = append(products, p)
		} else {
			products = append(products, existing)
		}
	}
	fmt.Printf("✓ 成功确保存在 %d 个测试产品\n", len(products))

	// 3. 创建客户价格表册和客户单价
	var countPrices int
	for _, c := range customers {
		var sheet models.CustomerPriceSheet
		err := db.Where("customer_id = ? AND is_default = ?", c.CustomerID, true).First(&sheet).Error
		if err != nil {
			sheet = models.CustomerPriceSheet{
				CustomerID: c.CustomerID,
				SheetName:  c.CustomerName + "默认价格表",
				SheetCode:  c.CustomerCode + "-DEFAULT",
				Remark:     "测试生成默认价格表",
				IsDefault:  true,
			}
			db.Create(&sheet)
		}

		for _, p := range products {
			var existing models.CustomerPrice
			err := db.Where("customer_id = ? AND sheet_id = ? AND product_id = ?", c.CustomerID, sheet.SheetID, p.ProductID).First(&existing).Error
			if err != nil {
				price := float64(10+rand.Intn(90)) + float64(rand.Intn(100))/100.0
				cp := models.CustomerPrice{
					SheetID:       sheet.SheetID,
					CustomerID:    c.CustomerID,
					CustomerName:  c.CustomerName,
					CustomerCode:  c.CustomerCode,
					ProductID:     p.ProductID,
					ProductCode:   p.ProductCode,
					ProductName:   p.ProductName,
					Specification: p.Specification,
					UnitPrice:     price,
					Remark:        "测试生成价格",
				}
				db.Create(&cp)
				countPrices++
			}
		}

		var sheetPriceCount int64
		db.Model(&models.CustomerPrice{}).Where("sheet_id = ?", sheet.SheetID).Count(&sheetPriceCount)
		db.Model(&models.CustomerPriceSheet{}).Where("sheet_id = ?", sheet.SheetID).Update("price_count", sheetPriceCount)
	}
	if countPrices > 0 {
		fmt.Printf("✓ 成功新增 %d 条客户单价记录\n", countPrices)
	} else {
		fmt.Println("✓ 客户单价记录已存在，跳过新增")
	}

	// 4. 创建销售订单
	var newOrders int
	for i := 1; i <= 5; i++ {
		customer := customers[rand.Intn(len(customers))]
		orderNo := fmt.Sprintf("SO-%s-%04d", time.Now().Format("20060102"), rand.Intn(10000)+1000)

		var existing models.Order
		err := db.Where("order_no = ?", orderNo).First(&existing).Error
		if err != nil {
			order := models.Order{
				OrderNo:      orderNo,
				CustomerID:   customer.CustomerID,
				OrderDate:    time.Now().AddDate(0, 0, -rand.Intn(30)),
				DeliveryDate: time.Now().AddDate(0, 0, rand.Intn(30)+5),
				OrderStatus:  "pending",
			}

			// 随机添加 1-3 个订单项
			numItems := rand.Intn(3) + 1
			for j := 0; j < numItems; j++ {
				product := products[rand.Intn(len(products))]

				// 查找对应的单价
				var cp models.CustomerPrice
				db.Where("customer_id = ? AND product_name = ? AND specification = ?", customer.CustomerID, product.ProductName, product.Specification).First(&cp)
				unitPrice := cp.UnitPrice
				if unitPrice == 0 {
					unitPrice = float64(50 + rand.Intn(50))
				}

				item := models.OrderItem{
					ProductID:         product.ProductID,
					Quantity:          rand.Intn(1000) + 100,
					DeliveredQuantity: 0,
					UnitPrice:         unitPrice,
				}
				order.Items = append(order.Items, item)
			}
			db.Create(&order)
			newOrders++
		}
	}
	if newOrders > 0 {
		fmt.Printf("✓ 成功新增 %d 个销售订单\n", newOrders)
	}

	// 5. 创建生产订单
	var newProdOrders int
	for i := 1; i <= 5; i++ {
		customer := customers[rand.Intn(len(customers))]
		product := products[rand.Intn(len(products))]

		prodNo := fmt.Sprintf("PO-%s-%04d", time.Now().Format("20060102"), rand.Intn(10000)+1000)
		orderNo := fmt.Sprintf("SO-%s-%04d", time.Now().Format("20060102"), rand.Intn(10000)+1000)

		var existing models.ProductionOrder
		err := db.Where("production_no = ?", prodNo).First(&existing).Error
		if err != nil {
			prodOrder := models.ProductionOrder{
				OrderNo:           orderNo,
				ProductionNo:      prodNo,
				CustomerID:        customer.CustomerID,
				CustomerName:      customer.CustomerName,
				ProductID:         product.ProductID,
				ProductName:       product.ProductName,
				Specification:     product.Specification,
				Quantity:          rand.Intn(5000) + 500,
				DeliveryDate:      time.Now().AddDate(0, 0, rand.Intn(20)+10),
				ProductType:       product.ProductType,
				OrderStatus:       "pending",
				CompletedQuantity: 0,
				Remark:            "测试生成生产单",
			}
			db.Create(&prodOrder)
			newProdOrders++
		}
	}
	if newProdOrders > 0 {
		fmt.Printf("✓ 成功新增 %d 个生产订单\n", newProdOrders)
	}

	fmt.Println("测试数据生成完毕！🎉")
}
