package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID        uint           `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"username"`
	Email     string         `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	Password  string         `gorm:"type:varchar(255);not null" json:"-"`
	Nickname  string         `gorm:"type:varchar(50)" json:"nickname"`
	Phone     string         `gorm:"type:varchar(20)" json:"phone"`
	Status    int8           `gorm:"type:tinyint;default:1" json:"status"` // 1:正常 2:禁用
	Role      string         `gorm:"type:tinyint;default:1" json:"role"`   // 1:普通用户 2:管理员
	LastLogin *time.Time     `gorm:"type:datetime" json:"last_login"`
	CreatedAt time.Time      `gorm:"type:datetime;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"type:datetime;autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// UserStatus 用户状态常量
const (
	UserStatusActive   int8 = 1 // 正常
	UserStatusDisabled int8 = 2 // 禁用
)

// UserRole 用户角色常量
const (
	UserRoleUser  = "user"
	UserRoleAdmin = "admin"
)

// BeforeCreate 创建前的钩子函数
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// 可以在这里添加创建前的逻辑，比如密码加密等
	return nil
}

// BeforeUpdate 更新前的钩子函数
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	// 可以在这里添加更新前的逻辑
	return nil
}

// IsActive 检查用户是否活跃
func (u *User) IsActive() bool {
	return u.Status == UserStatusActive
}

// IsAdmin 检查用户是否是管理员
func (u *User) IsAdmin() bool {
	return u.Role == UserRoleAdmin
}
