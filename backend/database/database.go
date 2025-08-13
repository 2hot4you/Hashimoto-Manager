package database

import (
	"healthy-backend/models"
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDatabase 初始化数据库连接
func InitDatabase() {
	var err error

	// 连接SQLite数据库
	DB, err = gorm.Open(sqlite.Open("healthy.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("无法连接到数据库:", err)
	}

	log.Println("数据库连接成功")

	// 自动迁移数据表
	err = DB.AutoMigrate(&models.ThyroidTest{})
	if err != nil {
		log.Fatal("数据表迁移失败:", err)
	}

	log.Println("数据表迁移完成")
}

// GetDB 获取数据库实例
func GetDB() *gorm.DB {
	return DB
}
