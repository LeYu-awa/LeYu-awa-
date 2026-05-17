package main

import (
	"fmt"
	"erp-new/backend/config"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/models"
)

func main() {
	v := core.InitViper()
	var cfg config.Config
	v.Unmarshal(&cfg)
	global.Cfg = &cfg
	db := core.InitDB(&cfg.Database)

	var tasks []models.ProcessTask
	db.Where("task_id IN (SELECT task_id FROM dispatch_records WHERE dispatch_no = 'PG202605-503')").Find(&tasks)
	for _, t := range tasks {
		fmt.Printf("Task %d: orderNo=%s, inboundQty=%d\n", t.TaskID, t.ProductionOrderNo, t.InboundQty)
	}
}
