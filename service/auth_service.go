package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"jwt_Demo/config"
	"jwt_Demo/model"
	"jwt_Demo/pkg"
	"net/http"
	"net/url"

	"golang.org/x/crypto/bcrypt"
)

// AuthService 认证业务
type AuthService struct{}

// Login 登录业务：bcrypt校验密码，生成access+refresh token，写入redis
func (s *AuthService) Login(username, password string) (*model.LoginResponse, error) {
	user, ok := model.MockDB[username]
	if !ok {
		return nil, errors.New("用户名不存在")
	}

	// ========= bcrypt校验密码 =========
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, errors.New("密码错误")
	}

	// 生成 AccessToken（短期用于接口鉴权）
	accessToken, err := pkg.GenerateToken(user.ID, user.Username, config.AccessTokenExp)
	if err != nil {
		return nil, errors.New("生成access_token失败")
	}
	// 生成 RefreshToken（长期用于刷新）
	refreshToken, err := pkg.GenerateToken(user.ID, user.Username, config.RefreshTokenExp)
	if err != nil {
		return nil, errors.New("生成refresh_token失败")
	}

	// Redis写入白名单
	_ = pkg.Rdb.Set(pkg.Ctx, config.RedisAccessPrefix+accessToken, user.ID, config.AccessTokenExp).Err()
	_ = pkg.Rdb.Set(pkg.Ctx, config.RedisRefreshPrefix+refreshToken, user.ID, config.RefreshTokenExp).Err()

	return &model.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// RefreshToken 刷新AccessToken业务
func (s *AuthService) RefreshToken(refreshToken string) (newAccessToken string, err error) {
	redisKey := config.RedisRefreshPrefix + refreshToken
	// 判断refreshToken是否存在redis白名单
	exist, err := pkg.Rdb.Exists(pkg.Ctx, redisKey).Result()
	if err != nil || exist == 0 {
		return "", errors.New("refresh_token无效，请重新登录")
	}

	// 解析refreshToken拿到用户信息
	claims, err := pkg.ParseToken(refreshToken)
	if err != nil {
		return "", errors.New("refresh_token解析失败")
	}

	// 生成新AccessToken
	newAccessToken, err = pkg.GenerateToken(claims.UserId, claims.Username, config.AccessTokenExp)
	if err != nil {
		return "", errors.New("生成新access_token失败")
	}

	// 把新access写入redis白名单
	_ = pkg.Rdb.Set(pkg.Ctx, config.RedisAccessPrefix+newAccessToken, claims.UserId, config.AccessTokenExp).Err()
	return newAccessToken, nil
}

// Logout 登出：删除access和refresh两个redis key
func (s *AuthService) Logout(accessToken string) error {
	// 解析access拿用户信息
	_, err := pkg.ParseToken(accessToken)
	if err != nil {
		return err
	}

	accessKey := config.RedisAccessPrefix + accessToken
	// 注意：这里简化，实际如果多设备，需要根据用户id查所有refresh；演示只删除当前设备的refresh
	// 为了演示：不删除refresh；如果需要登出全部设备需要额外维护映射
	_ = pkg.Rdb.Del(pkg.Ctx, accessKey).Err()
	return nil
}

// GithubOAuthLogin 第三方github登录业务
func (s *AuthService) GithubOAuthLogin(code string) (*model.LoginResponse, error) {
	// 1. code换取github access_token（后端http调用）
	form := url.Values{}
	form.Set("client_id", config.GithubClientID)
	form.Set("client_secret", config.GithubClientSecret)
	form.Set("code", code)
	form.Set("redirect_uri", config.OauthRedirectURI)

	req, _ := http.NewRequest("POST", config.GithubTokenURL, nil)
	req.URL.RawQuery = form.Encode()
	req.Header.Set("Accept", "application/json") // 关键：强制返回json，否则返回表单格式

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var ghTokenResp model.GithubTokenResp
	if err = json.Unmarshal(body, &ghTokenResp); err != nil || ghTokenResp.AccessToken == "" {
		return nil, errors.New("换取github token失败")
	}

	// 2. 使用github_access_token拉取用户信息
	userReq, _ := http.NewRequest("GET", config.GithubUserInfoURL, nil)
	userReq.Header.Set("Authorization", "token "+ghTokenResp.AccessToken)
	userResp, err := http.DefaultClient.Do(userReq)
	if err != nil {
		return nil, err
	}
	defer userResp.Body.Close()
	userBody, _ := io.ReadAll(userResp.Body)

	var ghUser model.GithubUserResp
	if err = json.Unmarshal(userBody, &ghUser); err != nil {
		msg := fmt.Sprintf("获取github用户信息失败:%v", err)
		return nil, errors.New(msg)
	}

	// 3. 查询内存MockDB：是否存在绑定该github_id的本地用户
	var localUser *model.User
	for _, u := range model.MockDB {
		if u.GithubId == ghUser.Id {
			localUser = u
			break
		}
	}

	// 如果不存在，则新建本地用户
	if localUser == nil {
		newID := int64(len(model.MockDB) + 1)
		localUser = &model.User{
			ID:       newID,
			Username: ghUser.Login,
			GithubId: ghUser.Id,
			Password: "", // github登录，无密码
		}
		model.MockDB[ghUser.Login] = localUser
	}

	// 4. 复用你原有逻辑，生成业务 access_token + refresh_token，写入Redis白名单
	accessToken, err := pkg.GenerateToken(localUser.ID, localUser.Username, config.AccessTokenExp)
	if err != nil {
		return nil, errors.New("生成access_token失败")
	}
	refreshToken, err := pkg.GenerateToken(localUser.ID, localUser.Username, config.RefreshTokenExp)
	if err != nil {
		return nil, errors.New("生成refresh_token失败")
	}

	// 写入redis白名单（和你Login逻辑保持完全一致）
	_ = pkg.Rdb.Set(pkg.Ctx, config.RedisAccessPrefix+accessToken, localUser.ID, config.AccessTokenExp).Err()
	_ = pkg.Rdb.Set(pkg.Ctx, config.RedisRefreshPrefix+refreshToken, localUser.ID, config.RefreshTokenExp).Err()

	return &model.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
