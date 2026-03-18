package core

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

func InitViper() *viper.Viper {
	v := viper.New()
	v.SetConfigName("config")
	v.AddConfigPath(".")
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		panic(fmt.Errorf("failed to read config: %w", err))
	}

	v.SetEnvPrefix("ERP")
	v.AutomaticEnv()

	v.BindEnv("database.host", "DATABASE_HOST")
	v.BindEnv("database.port", "DATABASE_PORT")
	v.BindEnv("database.user", "DATABASE_USER")
	v.BindEnv("database.password", "DATABASE_PASSWORD")
	v.BindEnv("database.dbname", "DATABASE_DB")
	v.BindEnv("server.host", "BACKEND_HOST", "ERP_SERVER_HOST")
	v.BindEnv("server.port", "BACKEND_PORT", "ERP_SERVER_PORT")

	if h := os.Getenv("DATABASE_HOST"); h != "" {
		v.Set("database.host", h)
	}
	if p := os.Getenv("DATABASE_PORT"); p != "" {
		v.Set("database.port", p)
	}
	if u := os.Getenv("DATABASE_USER"); u != "" {
		v.Set("database.user", u)
	}
	if pw := os.Getenv("DATABASE_PASSWORD"); pw != "" {
		v.Set("database.password", pw)
	}
	if db := os.Getenv("DATABASE_DB"); db != "" {
		v.Set("database.dbname", db)
	}
	if h := os.Getenv("BACKEND_HOST"); h != "" {
		v.Set("server.host", h)
	} else if h := os.Getenv("ERP_SERVER_HOST"); h != "" {
		v.Set("server.host", h)
	}
	if p := os.Getenv("BACKEND_PORT"); p != "" {
		v.Set("server.port", p)
	} else if p := os.Getenv("ERP_SERVER_PORT"); p != "" {
		v.Set("server.port", p)
	}

	return v
}
