package main

import (
	"erp-new/backend/config"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/models"
	"fmt"
)

func main() {
	fmt.Println("Starting to generate Team test data...")
	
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

	// 1. 创建基础身份/组别(Team)
	teams := []string{
		"生产一部",
		"生产二部",
		"质检部",
		"仓储部",
		"销售部",
		"采购部",
		"工程技术部",
		"财务部",
		"管理层",
	}

	var createdCount int
	for _, teamName := range teams {
		var existing models.Team
		err := db.Where("team_name = ?", teamName).First(&existing).Error
		if err != nil {
			// 不存在则创建
			team := models.Team{
				TeamName: teamName,
			}
			if err := db.Create(&team).Error; err == nil {
				createdCount++
				fmt.Printf("创建身份/组别成功: %s\n", teamName)
			} else {
				fmt.Printf("创建身份/组别失败 [%s]: %v\n", teamName, err)
			}
		} else {
			fmt.Printf("身份/组别已存在: %s\n", teamName)
		}
	}

	fmt.Printf("\n✓ 共成功新增 %d 个身份/组别测试数据！\n", createdCount)
}