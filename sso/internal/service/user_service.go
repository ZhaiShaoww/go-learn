package service

import (
	"context"

	"www.github.com/sso/internal/db"
	"www.github.com/sso/internal/models"
)

// UserService 用户相关业务逻辑
type UserService struct{}

// NewUserService 创建 UserService 实例（现在是无状态的，后面可以挂配置、日志等）
func NewUserService() *UserService {
	return &UserService{}
}

// ListUsers 查询用户列表
func (s *UserService) ListUsers(ctx context.Context) ([]models.User, error) {
	var users []models.User
	if err := db.DB.WithContext(ctx).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// CreateUser 创建用户
func (s *UserService) CreateUser(ctx context.Context, user *models.User) error {
	return db.DB.WithContext(ctx).Create(user).Error
}

// GetUser 获取单个用户
func (s *UserService) GetUser(ctx context.Context, id uint64) (*models.User, error) {
	var user models.User
	if err := db.DB.WithContext(ctx).First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新部分字段（示例：用户名、邮箱、手机号）
func (s *UserService) UpdateUser(ctx context.Context, id uint64, req *models.User) (*models.User, error) {
	user, err := s.GetUser(ctx, id)
	if err != nil {
		return nil, err
	}

	user.Username = req.Username
	user.Email = req.Email
	user.Phone = req.Phone

	if err := db.DB.WithContext(ctx).Save(user).Error; err != nil {
		return nil, err
	}
	return user, nil
}

// DeleteUser 软删除用户
func (s *UserService) DeleteUser(ctx context.Context, id uint64) error {
	return db.DB.WithContext(ctx).Delete(&models.User{}, id).Error
}

