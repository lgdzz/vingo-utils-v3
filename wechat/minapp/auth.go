package minapp

import (
	"fmt"

	"github.com/silenceper/wechat/v2/miniprogram/auth"
	"github.com/silenceper/wechat/v2/miniprogram/encryptor"
)

// AccessToken 获取小程序access_token
func (s *Api) AccessToken() string {
	token, err := s.GetAuth().GetAccessToken()
	if err != nil {
		panic(fmt.Sprintf("获取微信小程序access_token失败：%v", err))
	}
	return token
}

// Code2Session 通过登录凭证换取用户会话信息
func (s *Api) Code2Session(jsCode string) auth.ResCode2Session {
	result, err := s.GetAuth().Code2Session(jsCode)
	if err != nil {
		panic(fmt.Sprintf("微信小程序登录凭证校验失败：%v", err))
	}
	return result
}

// GetPhoneNumber 通过手机号凭证获取用户手机号
func (s *Api) GetPhoneNumber(code string) auth.PhoneInfo {
	result, err := s.GetAuth().GetPhoneNumber(code)
	if err != nil {
		panic(fmt.Sprintf("获取微信小程序用户手机号失败：%v", err))
	}
	return result.PhoneInfo
}

// DecryptUserData 解密小程序加密用户数据
func (s *Api) DecryptUserData(sessionKey, encryptedData, iv string) *encryptor.PlainData {
	result, err := s.GetEncryptor().Decrypt(sessionKey, encryptedData, iv)
	if err != nil {
		panic(fmt.Sprintf("解密微信小程序用户数据失败：%v", err))
	}
	return result
}
