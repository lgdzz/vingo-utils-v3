package official

import (
	"context"
	"fmt"

	"github.com/silenceper/wechat/v2/officialaccount/js"
	"github.com/silenceper/wechat/v2/officialaccount/oauth"
)

// OAuthRedirectURL 生成网页授权跳转地址
func (s *Api) OAuthRedirectURL(redirectURI, scope, state string) string {
	redirectURL, err := s.GetOauth().GetRedirectURL(redirectURI, scope, state)
	if err != nil {
		panic(fmt.Sprintf("生成微信公众号网页授权地址失败：%v", err))
	}
	return redirectURL
}

// OAuthUserByCode 通过网页授权code换取用户信息
func (s *Api) OAuthUserByCode(code string) oauth.UserInfo {
	userInfo, err := s.GetOauth().GetUserInfoByCodeContext(context.Background(), code)
	if err != nil {
		panic(fmt.Sprintf("获取微信公众号网页授权用户信息失败：%v", err))
	}
	return userInfo
}

// JSSDKConfig 获取JS-SDK签名配置
func (s *Api) JSSDKConfig(uri string) *js.Config {
	config, err := s.GetJs().GetConfig(uri)
	if err != nil {
		panic(fmt.Sprintf("获取微信公众号JS-SDK配置失败：%v", err))
	}
	return config
}
