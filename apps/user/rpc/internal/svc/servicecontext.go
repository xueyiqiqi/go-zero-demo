package svc

import (
	"example/apps/member/rpc/memberservice"
	dservice "example/apps/user/domain/user/service"
	"example/apps/user/infrastructure/service"
	"example/apps/user/rpc/internal/config"
	_ "github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config            config.Config
	UserServiceStruct dservice.UserServiceStruct
	MemberRpc         memberservice.MemberService
}

func NewServiceContext(c config.Config) *ServiceContext {
	// 创建数据库连接
	//db := sqlx.MustConnect("mysql", c.Mysql.DataSource)

	// 创建用户仓储
	//userRepo := mysql.NewUserRepository(db)

	// 创建用户服务
	userService := service.NewUserService([]byte(c.AuthUser.JwtKey))
	userServiceStruct := dservice.NewUserServiceStruct(userService)
	memberService := memberservice.NewMemberService(zrpc.MustNewClient(c.MemberRpc))
	return &ServiceContext{
		Config:            c,
		UserServiceStruct: userServiceStruct,
		MemberRpc:         memberService,
	}
}
