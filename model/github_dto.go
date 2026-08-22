package model

// GithubTokenResp code换取token返回结果
type GithubTokenResp struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	Scope       string `json:"scope"`
}

// GithubUserResp 获取github用户信息返回
type GithubUserResp struct {
	Id        int64  `json:"id"`    // github唯一ID
	Login     string `json:"login"` // github用户名
	AvatarUrl string `json:"avatar_url"`
}
