# 目录结构
```
zhixinitembank/
├── apps/            # 网关层和各个服务
|    ├──gateway      # 网关层负责HTTP接口和RPC接口的映射 		
|    ├──user         # 用户服务
|		├── domain   # 领域层--业务逻辑实现层
|		├── infrastructure  # 基础设施层--具体实现
|		├── rpc      # .proto文件及生成的代码
├──pkg               # 公共包
├──consumer          # 消息通知
```
