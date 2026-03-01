package global

import (
	"erp-new/backend/config"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

var (
	DB    *gorm.DB
	Log   *zap.Logger
	Cfg   *config.Config
	Viper interface{}
)
