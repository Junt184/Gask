package repository

import (
	"time"

	"github.com/hik/data-veil/internal/model"
	"github.com/hik/data-veil/pkg/utils"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() error {
	cfg := utils.GlobalConfig.Database

	var err error
	DB, err = gorm.Open(mysql.Open(cfg.Source), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		return err
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	// 防止连接过久导致 "driver: bad connection"
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	// 自动迁移表结构
	if err := DB.AutoMigrate(&model.MaskingPolicy{}); err != nil {
		return err
	}

	utils.Logger.Info("Database connection established successfully")
	return nil
}
