// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/31
// 描述: 方法适配器与输入输出契约
// *****************************************************************************

package sms

import "fmt"

// SendOption 短信发送请求参数
type SendOption struct {
	PhoneNumbers  []string          `json:"phoneNumbers"`            // 手机号列表；腾讯云需 E.164 格式如 +8613800138000
	SignName      string            `json:"signName,omitempty"`      // 短信签名，留空使用 Config.SignName
	TemplateCode  string            `json:"templateCode,omitempty"`  // 模板 Code/ID，留空使用 Config.TemplateCode
	TemplateParam map[string]string `json:"templateParam,omitempty"` // 模板变量；腾讯云按 key 排序后依次填充 ${1}、${2}
	OutId         string            `json:"outId,omitempty"`         // 业务流水号：阿里云 OutId、天翼云 sessionId、腾讯云 SessionContext
}

// SendResult 短信发送归一化结果
type SendResult struct {
	Provider  string         `json:"provider"`            // 驱动标识
	RequestId string         `json:"requestId,omitempty"` // 厂商请求ID
	BizId     string         `json:"bizId,omitempty"`     // 厂商发送流水号
	Code      string         `json:"code"`                // 厂商状态码
	Message   string         `json:"message,omitempty"`   // 厂商状态描述
	Raw       map[string]any `json:"raw,omitempty"`       // 归一化JSON响应，不暴露厂商SDK类型
}

// SendError 短信发送失败错误
type SendError struct {
	Provider  string // 驱动标识
	Code      string // 厂商错误码
	Message   string // 厂商错误描述
	RequestId string // 厂商请求ID
	Err       error  // 底层错误
}

// Error 返回错误描述
func (e *SendError) Error() string {
	msg := fmt.Sprintf("短信发送失败[%s]", e.Provider)
	if e.Code != "" {
		msg += " " + e.Code
	}
	if e.Message != "" {
		msg += "：" + e.Message
	}
	if e.Err != nil {
		msg += "：" + e.Err.Error()
	}
	return msg
}

// Unwrap 返回底层错误
func (e *SendError) Unwrap() error { return e.Err }

// Adapter 短信驱动适配器
type Adapter interface {
	Send(option SendOption) (SendResult, error)
}
