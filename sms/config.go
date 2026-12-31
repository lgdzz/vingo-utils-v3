// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/31
// 描述: 配置文件
// *****************************************************************************

package sms

import "net/http"

// Config 短信服务配置
type Config struct {
	Driver       string             `yaml:"driver" json:"driver"`             // 驱动：aliyun|tencent|tianyi
	AccessKey    string             `yaml:"accessKey" json:"accessKey"`       // 阿里云/天翼云 AccessKey，腾讯云 SecretId
	SecretKey    string             `yaml:"secretKey" json:"secretKey"`       // 阿里云/天翼云 SecurityKey，腾讯云 SecretKey
	Region       string             `yaml:"region" json:"region"`             // 区域，留空按驱动默认
	Endpoint     string             `yaml:"endpoint" json:"endpoint"`         // 自定义接口地址
	SmsSdkAppId  string             `yaml:"smsSdkAppId" json:"smsSdkAppId"`   // 腾讯云短信应用ID
	SignName     string             `yaml:"signName" json:"signName"`         // 默认短信签名
	TemplateCode string             `yaml:"templateCode" json:"templateCode"` // 默认短信模板 Code/ID
	Debug        bool               `yaml:"debug" json:"debug"`               // 是否输出调试信息
	Transport    *http.RoundTripper `yaml:"-" json:"-"`                       // 自定义HTTP传输层
}

// StringValue 当字符串为空时填充默认值
func (s *Config) StringValue(value *string, defaultValue string) {
	if *value == "" {
		*value = defaultValue
	}
}
