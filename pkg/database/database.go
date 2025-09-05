package database

import (
	"fmt"
	"log"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// Connect 初始化数据库连接
func Connect() {
	var err error
	// 使用 SQLite 作为示例数据库
	DB, err = gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	fmt.Println("Database connection successful")
}

// Migrate 迁移数据库
func Migrate() {
	fmt.Println("Migrating database...")
	// 这里会添加模型迁移
}