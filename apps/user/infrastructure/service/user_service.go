package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	rpc2 "example/apps/member/rpc/types/rpc"
	"example/apps/user/domain/user/entity"
	"example/apps/user/domain/user/service"
	"github.com/golang-jwt/jwt/v4"
	"github.com/pkg/errors"

	"time"
)

type userService struct {
	//userRepo repository.UserRepository
	jwtKey []byte
}

func (s *userService) Concert() (out *rpc2.ExampleRequest) {
	// 1. 先初始化结构体（分配内存）
	out = &rpc2.ExampleRequest{}

	// 2. 再对字段赋值
	out.Id = "1"

	return
}

// NewUserService 创建用户服务实现
func NewUserService(jwtKey []byte) service.UserService {
	return &userService{
		//userRepo: userRepo,
		jwtKey: jwtKey,
	}
}

// Login 实现用户登录
func (s *userService) Login(ctx context.Context, username, password string) (token string, err error) {
	// 查找用户
	//user, err := s.userRepo.FindByUsername(ctx, username)
	user := &entity.User{
		ID:        "2",
		Username:  "222",
		Password:  "2222",
		Nickname:  "22222",
		Age:       0,
		CreatedAt: time.Time{},
		UpdatedAt: time.Time{},
	}
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", errors.New("用户不存在")
	}

	// 验证密码
	if !s.validatePassword(user, password) {

	}

	// 生成token
	token, err = s.generateToken(user)
	if err != nil {
		return "", errors.New("生成token失败")
	}

	// 登录成功，返回用户信息和token
	return token, nil
}

// validatePassword 验证密码
func (s *userService) validatePassword(user *entity.User, password string) bool {
	return user.Password == s.encryptPassword(password)
}

// encryptPassword 加密密码
func (s *userService) encryptPassword(password string) string {
	hash := md5.New()
	hash.Write([]byte(password))
	return hex.EncodeToString(hash.Sum(nil))
}

// generateToken 生成JWT token
func (s *userService) generateToken(user *entity.User) (string, error) {
	claims := jwt.MapClaims{
		"id":       user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(), // 24小时过期
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtKey)
}
