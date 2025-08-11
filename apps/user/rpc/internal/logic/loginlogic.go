package logic

import (
	"context"
	"example/apps/user/rpc/internal/svc"
	"example/apps/user/rpc/types/rpc"
	"fmt"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Login 登录接口
func (l *LoginLogic) Login(in *rpc.LoginRequest) (*rpc.LoginResponse, error) {
	// 调用领域服务进行登录
	out := l.svcCtx.UserServiceStruct.Login(l.ctx, in)
	//调用其他服务
	inMem := l.svcCtx.UserServiceStruct.Concert()
	example, err := l.svcCtx.MemberRpc.Example(l.ctx, inMem)
	if err != nil {
		return nil, err
	}
	fmt.Println(example)
	return out, nil
}
