package service

import (
	"context"
	rpc2 "example/apps/member/rpc/types/rpc"
	"example/apps/user/rpc/types/rpc"
)

type UserServiceStruct struct {
	UserService
}

func NewUserServiceStruct(u UserService) UserServiceStruct {
	return UserServiceStruct{u}
}

// UserService 用户领域服务接口
type UserService interface {
	// Login 用户登录
	// 返回用户信息和token，如果登录失败则返回error
	Login(ctx context.Context, username, password string) (string, error)
	Concert() *rpc2.ExampleRequest
}

func (u *UserServiceStruct) Login(ctx context.Context, in *rpc.LoginRequest) (out *rpc.LoginResponse) {
	token, err := u.UserService.Login(ctx, in.Username, in.Password)
	if err != nil {
		return &rpc.LoginResponse{
			Code:    1,
			Message: err.Error(),
			Token:   "",
			Data:    nil,
		}
	}
	return &rpc.LoginResponse{
		Code:    0,
		Message: "",
		Token:   token,
		Data:    nil,
	}
}
