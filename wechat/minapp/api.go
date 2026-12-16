// Package minapp 微信小程序业务封装
package minapp

import (
	vRedis "github.com/lgdzz/vingo-utils-v3/redis"
	wcache "github.com/lgdzz/vingo-utils-v3/wechat/internal/cache"
	sdkwechat "github.com/silenceper/wechat/v2"
	"github.com/silenceper/wechat/v2/miniprogram"
	sdkconfig "github.com/silenceper/wechat/v2/miniprogram/config"
)

// Config 微信小程序配置
type Config struct {
	AppID          string      `json:"appId"`
	AppSecret      string      `json:"appSecret"`
	Token          string      `json:"token"`
	EncodingAESKey string      `json:"encodingAesKey"`
	RedisApi       *vRedis.Api // redis操作对象
	UseStableAK    bool        `json:"useStableAk"`
}

// Api 微信小程序业务封装
type Api struct {
	*Config
	*miniprogram.MiniProgram
}

// New 创建微信小程序实例
func New(config *Config) *Api {
	if config == nil {
		panic("微信小程序配置不能为空")
	}
	if config.RedisApi == nil || config.RedisApi.Client == nil {
		panic("微信小程序Redis配置不能为空")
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
		Config:      config,
		MiniProgram: sdkwechat.NewWechat().GetMiniProgram(cfg),
	}
}
