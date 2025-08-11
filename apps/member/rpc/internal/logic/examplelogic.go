package logic

import (
	"context"

	"example/apps/member/rpc/internal/svc"
	"example/apps/member/rpc/types/rpc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ExampleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewExampleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExampleLogic {
	return &ExampleLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// Example接口
func (l *ExampleLogic) Example(in *rpc.ExampleRequest) (*rpc.ExampleResponse, error) {
	// todo: add your logic here and delete this line

	return &rpc.ExampleResponse{Message: "我是会员服务"}, nil
}
