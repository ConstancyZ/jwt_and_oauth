package config

import "time"

// ===== Github OAuth2 配置  =====
const (
	GithubClientID     = "fbf331e825241b1b6795"
	GithubClientSecret = "58d4096c313ed1de9e0f5b78a1e9e12aabc9f2f6"
	GithubAuthURL      = "https://github.com/login/oauth/authorize"
	GithubTokenURL     = "https://github.com/login/oauth/access_token"
	GithubUserInfoURL  = "https://api.github.com/user"
	OauthRedirectURI   = "http://127.0.0.1:8080/oauth/github/callback"
	OauthStateTTL      = 300 * time.Second // state有效期5分钟，单位秒
	OauthState         = "oauth:state:"
)
