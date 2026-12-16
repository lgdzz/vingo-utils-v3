// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/14
// 描述: 微信统一入口与旧版小程序API兼容
// *****************************************************************************

package wechat

import (
	vRedis "github.com/lgdzz/vingo-utils-v3/redis"
	wcache "github.com/lgdzz/vingo-utils-v3/wechat/internal/cache"
	"github.com/lgdzz/vingo-utils-v3/wechat/minapp"
	"github.com/lgdzz/vingo-utils-v3/wechat/official"
)

// Config 微信统一配置
type Config struct {
	RedisApi *vRedis.Api      // 小程序与公众号共用的redis操作对象
	MiniApp  *minapp.Config   // 微信小程序配置
	Official *official.Config // 微信公众号配置（服务号与订阅号共用）
}

// Api 微信统一入口
type Api struct {
	Config   *Config
	MiniApp  *minapp.Api
	Official *official.Api
}

// New 创建微信统一入口
func New(config *Config) *Api {
	if config == nil {
		panic("微信配置不能为空")
	}
	if config.MiniApp == nil && config.Official == nil {
		panic("微信小程序或公众号配置不能为空")
	}

	redisApi := config.RedisApi
	if redisApi == nil || redisApi.Client == nil {
		if config.MiniApp != nil {
			redisApi = config.MiniApp.RedisApi
		}
		if (redisApi == nil || redisApi.Client == nil) && config.Official != nil {
			redisApi = config.Official.RedisApi
		}
	}
	if redisApi == nil || redisApi.Client == nil {
		panic("微信Redis配置不能为空")
	}

	api := &Api{Config: config}
	if config.MiniApp != nil {
		if config.MiniApp.RedisApi == nil {
			config.MiniApp.RedisApi = redisApi
		}
		api.MiniApp = minapp.New(config.MiniApp)
	}
	if config.Official != nil {
		if config.Official.RedisApi == nil {
			config.Official.RedisApi = redisApi
		}
		api.Official = official.New(config.Official)
	}
	return api
}

// MiniProgramConfig 旧版微信小程序配置兼容别名
type MiniProgramConfig = minapp.Config

// MiniProgram 旧版微信小程序实例兼容别名
type MiniProgram = minapp.Api

// Cache 微信SDK缓存适配器兼容别名
type Cache = wcache.Cache
