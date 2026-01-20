package migrate

import (
	"www.github.com/sso/internal/db"
	"www.github.com/sso/internal/models"
)

// Run 执行数据库迁移（建表等）
func Run() error {
	// 使用 GORM 自动迁移用户表
	if err := db.DB.AutoMigrate(&models.User{}); err != nil {
		return err
	}
	return nil
}
