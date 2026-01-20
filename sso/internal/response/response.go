package response

import (
	"encoding/json"
	"net/http"
)

// Response 通用返回结构
type Response struct {
	Code    int         `json:"code"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message"`
}

// JSON 统一的 JSON 返回方法
// httpStatus 用于设置 HTTP 状态码，同时也作为默认的业务 code 返回给前端
func JSON(w http.ResponseWriter, httpStatus int, data interface{}, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(httpStatus)
	resp := Response{
		Code:    httpStatus,
		Data:    data,
		Message: msg,
	}
	_ = json.NewEncoder(w).Encode(resp)
}
