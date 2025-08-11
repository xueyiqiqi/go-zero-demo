package repository

import (
	"context"
	"example/apps/user/domain/user/entity"
)

// UserRepository 用户仓储接口
type UserRepository interface {
	// FindByUsername 根据用户名查找用户
	FindByUsername(ctx context.Context, username string) (*entity.User, error)

	// Save 保存用户信息
	Save(ctx context.Context, user *entity.User) error

	// Update 更新用户信息
	Update(ctx context.Context, user *entity.User) error

	// Delete 删除用户
	Delete(ctx context.Context, id string) error
}
