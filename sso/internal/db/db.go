package db

import (
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DB 是全局复用的 GORM 数据库连接
var DB *gorm.DB

// Init 初始化数据库连接（使用 GORM）
func Init() {
	// 注意：需要确保 MySQL 里已经手动创建好了 testdb 这个数据库
	dsn := "root:123456@tcp(localhost:3306)/testdb?charset=utf8mb4&parseTime=true"

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("open gorm db error:", err)
	}
}

// Close 关闭数据库连接（GORM 需要拿到底层 sql.DB）
func Close() {
	if DB == nil {
		return
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return
	}
	_ = sqlDB.Close()
}
