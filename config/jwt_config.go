package config

import "time"

const (
	JwtSecret       = "my-super-secret-key-2026-prod-change-me"
	AccessTokenExp  = time.Hour * 2      // AccessToken有效期2小时（业务鉴权）
	RefreshTokenExp = time.Hour * 24 * 7 // RefreshToken有效期7天（刷新令牌）

	RedisAddr = "127.0.0.1:6379"
	RedisPass = ""
	RedisDB   = 0

	RedisAccessPrefix  = "access:"
	RedisRefreshPrefix = "refresh:"
)
