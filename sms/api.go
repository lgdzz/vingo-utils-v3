// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/31
// 描述: 短信服务入口
// *****************************************************************************

package sms

// Api 短信服务入口
type Api struct {
	Config Config
	Adapter
}

const (
	// AliyunSms 阿里云短信驱动
	AliyunSms = "aliyun"
	// TencentSms 腾讯云短信驱动
	TencentSms = "tencent"
	// TianyiSms 天翼云短信驱动
	TianyiSms = "tianyi"
)

// NewSMS 根据驱动创建短信服务实例
func NewSMS(config Config) *Api {
	var api *Api
	switch config.Driver {
	case AliyunSms:
		api = NewAliYun(config)
		api.Adapter = NewAliYunAdapter(&api.Config)
	case TencentSms:
		api = NewTencent(config)
		api.Adapter = NewTencentAdapter(&api.Config)
	case TianyiSms:
		api = NewTianyi(config)
		api.Adapter = NewTianyiAdapter(&api.Config)
	default:
		panic("sms驱动不存在")
	}
	return api
}
