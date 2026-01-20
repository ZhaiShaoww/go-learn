package handler

import (
	"fmt"
	"net/http"
)

// HelloHandler 简单测试用的 hello 路由
func HelloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "hello world")
}
