package handler

import (
	"fmt"
	"jwt_Demo/config"
	"jwt_Demo/model"
	"jwt_Demo/pkg"
	"jwt_Demo/service"
	"log"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var authSvc = service.AuthService{}

// Login 登录接口
func Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}

	resp, err := authSvc.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "登录成功", "data": resp})
}

// RefreshAccessToken 刷新access token接口
func RefreshAccessToken(c *gin.Context) {
	var req model.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "参数错误"})
		return
	}

	newAccess, err := authSvc.RefreshToken(req.RefreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"msg":  "刷新token成功",
		"data": gin.H{"access_token": newAccess},
	})
}

// Logout 登出接口
func Logout(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	accessToken := authHeader[7:]
	err := authSvc.Logout(accessToken)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "登出成功"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "登出成功"})
}

// UserInfo 获取用户信息测试接口
func UserInfo(c *gin.Context) {
	userId, _ := c.Get("user_id")
	username, _ := c.Get("username")
	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{"user_id": userId, "username": username},
	})
}

// OauthGithubLogin 跳转github授权页
func OauthGithubLogin(c *gin.Context) {
	//生成防CSRF state，存入Redis
	state := uuid.NewString()
	stateKey := config.OauthState + state
	err := pkg.Rdb.Set(pkg.Ctx, stateKey, "1", config.OauthStateTTL).Err()
	if err != nil {
		log.Printf("保存state到redis失败, err=%v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "生成state凭证失败"})
		return
	}

	params := url.Values{}
	params.Set("client_id", config.GithubClientID)
	params.Set("redirect_uri", config.OauthRedirectURI)
	params.Set("response_type", "code")
	params.Set("scope", "read:user")
	params.Set("state", state)

	redirectUrl := fmt.Sprintf("%s?%s", config.GithubAuthURL, params.Encode())
	c.Redirect(http.StatusFound, redirectUrl)
}

// OauthGithubCallback github回调接口
func OauthGithubCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
	if code == "" || state == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "缺少code或state参数"})
		return
	}

	//校验state
	stateKey := config.OauthState + state
	exist, err := pkg.Rdb.Exists(pkg.Ctx, stateKey).Result()
	if err != nil || exist == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "state非法或过期"})
		return
	}
	err = pkg.Rdb.Del(pkg.Ctx, stateKey).Err() // state一次性，用完删除
	if err != nil {
		log.Printf("redis删除state失败, err=%v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "redis删除state失败"})
		return
	}

	//调用service层完成第三方登录业务
	resp, err := authSvc.GithubOAuthLogin(code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"msg":  "github登录成功",
		"data": resp,
	})
}
