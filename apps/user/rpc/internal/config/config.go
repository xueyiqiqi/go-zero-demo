package config

import "github.com/zeromicro/go-zero/zrpc"

type Config struct {
	zrpc.RpcServerConf

	// JWT配置
	AuthUser struct {
		JwtKey string `yaml:"JwtKey"`
	} `yaml:"AuthUser"`

	// 会员服务配置
	MemberRpc zrpc.RpcClientConf
}
