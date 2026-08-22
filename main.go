package main

import (
	"jwt_Demo/handler"
	"jwt_Demo/middleware"
	"jwt_Demo/pkg"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化Redis
	if err := pkg.InitRedis(); err != nil {
		log.Fatal("redis初始化失败：", err)
	}

	r := gin.Default()

	// ========== 新增 OAuth 公开路由（无/api前缀，不需要鉴权） ==========
	r.GET("/oauth/github/login", handler.OauthGithubLogin)
	r.GET("/oauth/github/callback", handler.OauthGithubCallback)
	
	// 公开路由
	public := r.Group("/api")
	public.POST("/login", handler.Login)
	public.POST("/refresh-token", handler.RefreshAccessToken)

	// 需要鉴权路由
	authGroup := r.Group("/api")
	authGroup.Use(middleware.AuthMiddleware())
	authGroup.POST("/logout", handler.Logout)
	authGroup.GET("/user/info", handler.UserInfo)

	log.Println("服务启动 :8080")
	_ = r.Run(":8080")
}
