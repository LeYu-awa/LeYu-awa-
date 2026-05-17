//go:build ignore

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
	fmt.Println("Starting to generate dashboard test data...")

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

	rand.Seed(time.Now().UnixNano())

	// 1. 确保有产品
	var products []models.Product
	db.Find(&products)
	if len(products) == 0 {
		fmt.Println("没有找到产品，请先运行 seed.go")
		return
	}

	// 2. 确保有客户
	var customers []models.Customer
	db.Find(&customers)
	if len(customers) == 0 {
		fmt.Println("没有找到客户，请先运行 seed.go")
		return
	}

	// 3. 为过去 30 天每天生成 1-3 个订单，确保走势图好看
	fmt.Println("正在为过去 30 天生成销售订单...")
	for i := 0; i <= 30; i++ {
		date := time.Now().AddDate(0, 0, -i)

		// 每天随机 1 到 3 个订单
		numOrders := rand.Intn(3) + 1
		for j := 0; j < numOrders; j++ {
			customer := customers[rand.Intn(len(customers))]
			orderNo := fmt.Sprintf("SO-MOCK-%s-%04d", date.Format("20060102"), rand.Intn(10000))

			order := models.Order{
				OrderNo:      orderNo,
				CustomerID:   customer.CustomerID,
				OrderDate:    date,
				DeliveryDate: date.AddDate(0, 0, rand.Intn(10)+5),
				OrderStatus:  "pending",
			}

			// 随机添加 1-4 个订单项
			numItems := rand.Intn(4) + 1
			for k := 0; k < numItems; k++ {
				product := products[rand.Intn(len(products))]

				item := models.OrderItem{
					ProductID:         product.ProductID,
					Quantity:          rand.Intn(500) + 10,
					DeliveredQuantity: 0,
					UnitPrice:         float64(20 + rand.Intn(80)),
				}
				order.Items = append(order.Items, item)
			}
			db.Create(&order)
		}
	}

	fmt.Println("✓ 过去30天销售数据生成完毕！可以去首页查看折线图和条形图了。🎉")
}
