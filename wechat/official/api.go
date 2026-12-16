// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/14
// 描述: 微信公众号业务封装（服务号与订阅号共用）
// *****************************************************************************

// Package official 微信公众号业务封装
package official

import (
	vRedis "github.com/lgdzz/vingo-utils-v3/redis"
	wcache "github.com/lgdzz/vingo-utils-v3/wechat/internal/cache"
	sdkwechat "github.com/silenceper/wechat/v2"
	"github.com/silenceper/wechat/v2/officialaccount"
	sdkconfig "github.com/silenceper/wechat/v2/officialaccount/config"
)

// Config 微信公众号配置
type Config struct {
	AppID          string      `json:"appId"`
	AppSecret      string      `json:"appSecret"`
	Token          string      `json:"token"`
	EncodingAESKey string      `json:"encodingAesKey"`
	RedisApi       *vRedis.Api // redis操作对象
	UseStableAK    bool        `json:"useStableAk"`
}

// Api 微信公众号业务封装
type Api struct {
	*Config
	*officialaccount.OfficialAccount
}

// New 创建微信公众号实例
func New(config *Config) *Api {
	if config == nil {
		panic("微信公众号配置不能为空")
	}
	if config.RedisApi == nil || config.RedisApi.Client == nil {
		panic("微信公众号Redis配置不能为空")
	}

	cfg := &sdkconfig.Config{
		AppID:          config.AppID,
		AppSecret:      config.AppSecret,
		Token:          config.Token,
		EncodingAESKey: config.EncodingAESKey,
		Cache:          wcache.New(config.RedisApi),
		UseStableAK:    config.UseStableAK,
	}
	return &Api{
		Config:          config,
		OfficialAccount: sdkwechat.NewWechat().GetOfficialAccount(cfg),
	}
}
