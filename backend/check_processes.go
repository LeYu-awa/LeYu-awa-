//go:build ignore

package main

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func checkProcessesMain() {
	dsn := "erp_user:erp123456@tcp(127.0.0.1:3306)/erp_db?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("failed to connect:", err)
		return
	}
	var names []string
	db.Raw("SELECT DISTINCT step_name FROM process_tasks").Scan(&names)
	fmt.Println("Step Names:", names)
}
