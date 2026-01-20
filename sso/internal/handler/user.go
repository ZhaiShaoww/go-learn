package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"www.github.com/sso/internal/models"
	"www.github.com/sso/internal/response"
	"www.github.com/sso/internal/service"
)

// 可以后面通过依赖注入/单例管理，这里先简单初始化一个
var userSvc = service.NewUserService()

// UsersHandler 处理 /users 路由：GET 列表，POST 创建
func UsersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// 查询全部用户（简单示例，实际可分页）
		users, err := userSvc.ListUsers(r.Context())
		if err != nil {
			response.JSON(w, http.StatusInternalServerError, nil, err.Error())
			return
		}
		response.JSON(w, http.StatusOK, users, "查询成功")
	case http.MethodPost:
		// 创建用户
		var req models.User
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.JSON(w, http.StatusBadRequest, nil, "invalid json: "+err.Error())
			return
		}
		if err := userSvc.CreateUser(r.Context(), &req); err != nil {
			response.JSON(w, http.StatusInternalServerError, nil, err.Error())
			return
		}
		response.JSON(w, http.StatusOK, req, "创建用户成功")
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// UserDetailHandler 处理 /users/{id} 路由：GET 详情，PUT 更新，DELETE 删除
func UserDetailHandler(w http.ResponseWriter, r *http.Request) {
	// 简单从 URL 中解析 ID，例如 /users/123
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 2 || parts[0] != "users" {
		http.NotFound(w, r)
		return
	}
	id, err := strconv.ParseUint(parts[1], 10, 64)
	if err != nil {
		response.JSON(w, http.StatusBadRequest, nil, "invalid id")
		return
	}
	switch r.Method {
	case http.MethodGet:
		u, err := userSvc.GetUser(r.Context(), id)
		if err != nil {
			response.JSON(w, http.StatusNotFound, nil, err.Error())
			return
		}
		response.JSON(w, http.StatusOK, u, "success")
	case http.MethodPut:
		var req models.User
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			response.JSON(w, http.StatusBadRequest, nil, "invalid json: "+err.Error())
			return
		}
		u, err := userSvc.UpdateUser(r.Context(), id, &req)
		if err != nil {
			response.JSON(w, http.StatusInternalServerError, nil, err.Error())
			return
		}
		response.JSON(w, http.StatusOK, u, "success")
	case http.MethodDelete:
		// 软删除
		if err := userSvc.DeleteUser(r.Context(), id); err != nil {
			response.JSON(w, http.StatusInternalServerError, nil, err.Error())
			return
		}
		response.JSON(w, http.StatusOK, nil, "success")
	default:
		response.JSON(w, http.StatusMethodNotAllowed, nil, "method not allowed")
	}
}
