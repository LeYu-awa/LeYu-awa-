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

	var records []models.DispatchRecord
	db.Where("dispatch_no = ?", "PG202605-503").Find(&records)

	for _, r := range records {
		var task models.ProcessTask
		db.First(&task, r.TaskID)
		fmt.Printf("Record %d: TaskID %d, Task.ProductionOrderNo: '%s'\n", r.RecordID, r.TaskID, task.ProductionOrderNo)
	}
}
