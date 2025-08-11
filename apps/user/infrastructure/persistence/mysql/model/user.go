package model

import (
	"example/apps/user/domain/user/entity"
	"time"
)

// User 用户数据库模型
type User struct {
	ID        string    `db:"id"`
	Username  string    `db:"username"`
	Password  string    `db:"password"`
	Nickname  string    `db:"nickname"`
	Age       int32     `db:"age"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// ToEntity 转换为领域实体
func (u *User) ToEntity() *entity.User {
	return &entity.User{
		ID:        u.ID,
		Username:  u.Username,
		Password:  u.Password,
		Nickname:  u.Nickname,
		Age:       u.Age,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// FromEntity 从领域实体转换
func (u *User) FromEntity(user *entity.User) {
	u.ID = user.ID
	u.Username = user.Username
	u.Password = user.Password
	u.Nickname = user.Nickname
	u.Age = user.Age
	u.CreatedAt = user.CreatedAt
	u.UpdatedAt = user.UpdatedAt
}
