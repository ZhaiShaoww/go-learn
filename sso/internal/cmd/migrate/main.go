package main

import (
	"log"

	"www.github.com/sso/internal/db"
	"www.github.com/sso/internal/migrate"
)

// 迁移命令入口：只负责连接数据库并执行迁移
func main() {
	db.Init()
	defer db.Close()

	if err := migrate.Run(); err != nil {
		log.Fatal("migrate error:", err)
	}
}
