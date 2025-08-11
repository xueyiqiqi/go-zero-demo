package mysql

import (
	"context"
	"database/sql"
	"example/apps/user/domain/user/entity"
	"example/apps/user/infrastructure/persistence/mysql/model"
	"github.com/jmoiron/sqlx"
)

type userRepository struct {
	db *sqlx.DB
}

// NewUserRepository 创建用户仓储实现
func NewUserRepository(db *sqlx.DB) *userRepository {
	return &userRepository{db: db}
}

// FindByUsername 根据用户名查找用户
func (r *userRepository) FindByUsername(ctx context.Context, username string) (*entity.User, error) {
	var user model.User
	query := `SELECT * FROM user WHERE username = ?`
	err := r.db.GetContext(ctx, &user, query, username)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return user.ToEntity(), nil
}

// Save 保存用户信息
func (r *userRepository) Save(ctx context.Context, user *entity.User) error {
	var model model.User
	model.FromEntity(user)

	query := `INSERT INTO user (id, username, password, nickname, age, created_at, updated_at) 
			VALUES (:id, :username, :password, :nickname, :age, :created_at, :updated_at)`

	_, err := r.db.NamedExecContext(ctx, query, model)
	return err
}

// Update 更新用户信息
func (r *userRepository) Update(ctx context.Context, user *entity.User) error {
	var model model.User
	model.FromEntity(user)

	query := `UPDATE user SET 
			password = :password,
			nickname = :nickname,
			age = :age,
			updated_at = :updated_at
			WHERE id = :id`

	_, err := r.db.NamedExecContext(ctx, query, model)
	return err
}

// Delete 删除用户
func (r *userRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM user WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
