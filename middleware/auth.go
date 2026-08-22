package middleware

import (
	"jwt_Demo/config"
	"jwt_Demo/pkg"
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/redis/go-redis/v9"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) < 7 || authHeader[:7] != "Bearer " {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "未携带Bearer token"})
			c.Abort()
			return
		}
		accessToken := authHeader[7:]

		// 解析JWT
		claims, err := pkg.ParseToken(accessToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "token无效或过期"})
			c.Abort()
			return
		}

		// 校验Redis白名单 access:{token}
		key := config.RedisAccessPrefix + accessToken
		exist, err := pkg.Rdb.Exists(pkg.Ctx, key).Result()
		if err != nil || exist == 0 {
			c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": "token已失效，请重新登录"})
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserId)
		c.Set("username", claims.Username)
		c.Next()
	}
}
