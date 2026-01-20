package models

import (
	"time"
)

// User 用户表模型（对应 users 表）
type User struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement;comment:主键ID" json:"id"`
	Username  string    `gorm:"column:username;size:64;not null;uniqueIndex:uk_username;comment:用户名" json:"username"`
	Email     *string   `gorm:"column:email;size:128;uniqueIndex:uk_email;comment:邮箱" json:"email,omitempty"`
	Phone     *string   `gorm:"column:phone;size:20;uniqueIndex:uk_phone;comment:手机号" json:"phone,omitempty"`
	Password  string    `gorm:"column:password;size:255;not null;comment:密码（加密后的）" json:"password"`
	CreatedAt time.Time `gorm:"column:created_at;comment:创建时间" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;comment:更新时间" json:"updated_at"`
	IsDelete  int8      `gorm:"column:is_delete;not null;default:0;comment:是否删除：1-删除，0-未删除" json:"is_delete"`
}

// TableName 指定用户表表名
func (User) TableName() string {
	return "users"
}
