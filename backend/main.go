package main

import (
	"erp-new/backend/config"
	"erp-new/backend/controller"
	"erp-new/backend/core"
	"erp-new/backend/global"
	"erp-new/backend/repository"
	"erp-new/backend/routes"
	"erp-new/backend/service"
	"fmt"
	"github.com/gin-gonic/gin"
)

func main() {
	v := core.InitViper()
	var cfg config.Config
	if err := v.Unmarshal(&cfg); err != nil {
		panic(fmt.Errorf("failed to unmarshal config: %w", err))
	}
	global.Cfg = &cfg

	global.Log = core.InitZap(&cfg.Log)
	defer global.Log.Sync()

	db := core.InitDB(&cfg.Database)
	_ = db
	core.AutoMigrate()

	userRepo := repository.NewUserRepository(global.DB)
	userService := service.NewUserService(userRepo)
	controller.InitUserService(userService)

	customerRepo := repository.NewCustomerRepository(global.DB)
	customerService := service.NewCustomerService(customerRepo)
	controller.InitCustomerService(customerRepo)
	_ = customerService

	r := gin.Default()
	routes.InitRoutes(r)

	global.Log.Info("Server starting...")
	fmt.Printf("Server running on %s:%d\n", cfg.Server.Host, cfg.Server.Port)
	r.Run(fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port))
}
