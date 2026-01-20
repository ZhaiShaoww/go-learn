package main

import (
	"fmt"
	"log"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"

	"www.github.com/sso/internal/db"
	"www.github.com/sso/internal/handler"
)

// 初始化数据库连接（仅作为 Web 服务使用）
func init() {
	db.Init()
}

func main() {
	// 程序退出时关闭数据库连接
	defer db.Close()

	http.HandleFunc("/", handler.HelloHandler)
	// Swagger UI（使用第三方 http-swagger）& Spec
	http.Handle("/swagger/", httpSwagger.Handler(httpSwagger.URL("/swagger/openapi.json")))
	http.HandleFunc("/swagger/openapi.json", handler.SwaggerSpec)
	// 用户相关 CRUD
	http.HandleFunc("/users", handler.UsersHandler)       // 列表 & 创建
	http.HandleFunc("/users/", handler.UserDetailHandler) // 详情 & 更新 & 删除

	fmt.Println("server starting on http://localhost:8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
