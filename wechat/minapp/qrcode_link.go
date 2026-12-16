package minapp

import (
	"fmt"

	"github.com/silenceper/wechat/v2/miniprogram/qrcode"
	"github.com/silenceper/wechat/v2/miniprogram/urllink"
	"github.com/silenceper/wechat/v2/miniprogram/urlscheme"
)

// WXACodeUnlimit 生成不限制数量的小程序码
func (s *Api) WXACodeUnlimit(scene, page string, width int) []byte {
	data, err := s.GetQRCode().GetWXACodeUnlimit(qrcode.QRCoder{
		Scene: scene,
		Page:  page,
		Width: width,
	})
	if err != nil {
		panic(fmt.Sprintf("生成微信小程序码失败：%v", err))
	}
	return data
}

// GenerateScheme 生成小程序URL Scheme
func (s *Api) GenerateScheme(params *urlscheme.USParams) string {
	link, err := s.GetSURLScheme().Generate(params)
	if err != nil {
		panic(fmt.Sprintf("生成微信小程序URL Scheme失败：%v", err))
	}
	return link
}

// GenerateURLLink 生成小程序URL Link
func (s *Api) GenerateURLLink(params *urllink.ULParams) string {
	link, err := s.GetURLLink().Generate(params)
	if err != nil {
		panic(fmt.Sprintf("生成微信小程序URL Link失败：%v", err))
	}
	return link
}

// GenerateShortLink 生成小程序短链接
func (s *Api) GenerateShortLink(pageURL, pageTitle string, permanent bool) string {
	shortLink := s.GetShortLink()
	var (
		link string
		err  error
	)
	if permanent {
		link, err = shortLink.GenerateShortLinkPermanent(pageURL, pageTitle)
	} else {
		link, err = shortLink.GenerateShortLinkTemp(pageURL, pageTitle)
	}
	if err != nil {
		panic(fmt.Sprintf("生成微信小程序短链接失败：%v", err))
	}
	return link
}
