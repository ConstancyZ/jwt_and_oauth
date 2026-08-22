jwt-Demo/
├── go.mod
├── go.sum
├── main.go                 # 程序入口，初始化、注册路由
├── config
│   └── config.go           # 统一配置：JWT密钥、过期时间、Redis配置
├── model
│   ├── user.go             # 用户模型
│   └── dto.go              # 请求/响应结构体DTO
├── service
│   └── auth_service.go     # 业务层：登录、刷新token、登出业务逻辑
├── handler
│   └── auth_handler.go     # http处理器，只处理请求入参、返回响应，调用service
├── middleware
│   └── auth.go             # JWT鉴权中间件
└── pkg
├── jwt_util.go         # JWT工具：生成、解析token
└── redis_util.go       # Redis客户端初始化

AccessToken vs RefreshToken
类型	作用	有效期	是否用于接口鉴权
AccessToken	访问业务接口	2 小时	✅是，中间件校验
RefreshToken	只用来刷新 access	7 天	❌禁止拿来请求业务接口
