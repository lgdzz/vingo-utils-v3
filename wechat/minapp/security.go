package minapp

import (
	"fmt"

	"github.com/silenceper/wechat/v2/miniprogram/security"
)

// CheckText 检测文本内容是否违规
func (s *Api) CheckText(openID, content string, scene security.MsgScene) security.MsgCheckResponse {
	result, err := s.GetSecurity().MsgCheck(&security.MsgCheckRequest{
		OpenID:  openID,
		Scene:   scene,
		Content: content,
	})
	if err != nil {
		panic(fmt.Sprintf("微信小程序文本内容检测失败：%v", err))
	}
	return result
}

// CheckMediaAsync 异步检测图片或音频内容，返回追溯ID
func (s *Api) CheckMediaAsync(mediaURL string, mediaType uint8, openID string, scene uint8) string {
	traceID, err := s.GetSecurity().MediaCheckAsync(&security.MediaCheckAsyncRequest{
		MediaURL:  mediaURL,
		MediaType: mediaType,
		OpenID:    openID,
		Scene:     scene,
	})
	if err != nil {
		panic(fmt.Sprintf("微信小程序媒体内容检测失败：%v", err))
	}
	return traceID
}
