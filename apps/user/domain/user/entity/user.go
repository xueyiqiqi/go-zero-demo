package entity

import (
	"errors"
	"time"
)

// User 用户实体
type User struct {
	ID        string
	Username  string
	Password  string
	Nickname  string
	Age       int32
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewUser 创建新用户
func NewUser(username, password, nickname string, age int32) (*User, error) {
	if err := validateUsername(username); err != nil {
		return nil, err
	}
	if err := validatePassword(password); err != nil {
		return nil, err
	}

	return &User{
		Username:  username,
		Password:  password, // 注意：实际密码加密应在基础设施层处理
		Nickname:  nickname,
		Age:       age,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

// ValidatePassword 验证密码
func (u *User) ValidatePassword(password string) bool {
	// 注意：实际密码验证逻辑应在基础设施层处理
	return u.Password == password
}

// validateUsername 验证用户名
func validateUsername(username string) error {
	if len(username) < 3 || len(username) > 20 {
		return errors.New("用户名长度必须在3-20个字符之间")
	}
	return nil
}

// validatePassword 验证密码
func validatePassword(password string) error {
	if len(password) < 6 || len(password) > 20 {
		return errors.New("密码长度必须在6-20个字符之间")
	}
	return nil
}