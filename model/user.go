package model

// User 用户模型，对应数据库表
type User struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Password string `json:"-"`         // json序列化忽略密码，不会返回前端
	GithubId int64  `json:"github_id"` // 新增：第三方账号唯一标识
}

// MockDB 模拟数据库，实际替换MySQL/GORM
var MockDB = map[string]*User{
	// 密码明文123456，bcrypt加密后的hash
	"admin": {
		ID:       1,
		Username: "admin",
		Password: "$2a$10$HlcNOoaU/oAgUqiCqAPnPOHwyEA2/OIJHsiQmws16qpNI0476cYs.",
	},
}
