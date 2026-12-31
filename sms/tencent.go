// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/31
// 描述: 腾讯云短信驱动
// *****************************************************************************

package sms

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	tencentDefaultEndpoint = "https://sms.tencentcloudapi.com"
	tencentDefaultRegion   = "ap-guangzhou"
	tencentVersion         = "2021-01-11"
	tencentService         = "sms"
)

// NewTencent 创建腾讯云短信入口
func NewTencent(config Config) *Api {
	return &Api{Config: config}
}

// TencentAdapter 腾讯云短信适配器
type TencentAdapter struct {
	*Config
}

// NewTencentAdapter 创建腾讯云短信适配器
func NewTencentAdapter(config *Config) *TencentAdapter {
	return &TencentAdapter{Config: config}
}

// Send 发送短信（TC3-HMAC-SHA256 签名）
func (s TencentAdapter) Send(option SendOption) (SendResult, error) {
	result := SendResult{Provider: TencentSms}
	opt, err := resolveOption(s.Config, option)
	if err != nil {
		return result, newSendError(TencentSms, "", "", "", err)
	}
	if s.Config.AccessKey == "" || s.Config.SecretKey == "" || s.Config.SmsSdkAppId == "" {
		return result, newSendError(TencentSms, "", "", "", fmt.Errorf("腾讯云SecretId、SecretKey或SmsSdkAppId不能为空"))
	}

	endpoint := s.Config.Endpoint
	if endpoint == "" {
		endpoint = tencentDefaultEndpoint
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return result, newSendError(TencentSms, "", "", "", fmt.Errorf("腾讯云接口地址无效：%s", endpoint))
	}
	region := s.Config.Region
	if region == "" {
		region = tencentDefaultRegion
	}

	bodyMap := map[string]any{
		"SmsSdkAppId":      s.Config.SmsSdkAppId,
		"SignName":         opt.SignName,
		"TemplateId":       opt.TemplateCode,
		"PhoneNumberSet":   opt.PhoneNumbers,
		"TemplateParamSet": sortedTemplateParams(opt.TemplateParam),
	}
	if opt.OutId != "" {
		bodyMap["SessionContext"] = opt.OutId
	}
	payload, err := json.Marshal(bodyMap)
	if err != nil {
		return result, newSendError(TencentSms, "", "", "", err)
	}

	now := time.Now().UTC()
	timestamp := strconv.FormatInt(now.Unix(), 10)
	date := now.Format("2006-01-02")

	canonicalHeaders := "content-type:application/json\nhost:" + u.Host + "\n"
	signedHeaders := "content-type;host"
	canonicalRequest := http.MethodPost + "\n/\n\n" + canonicalHeaders + "\n" + signedHeaders + "\n" + sha256Hex(payload)
	credentialScope := date + "/" + tencentService + "/tc3_request"
	stringToSign := "TC3-HMAC-SHA256\n" + timestamp + "\n" + credentialScope + "\n" + sha256Hex([]byte(canonicalRequest))

	secretDate := hmacSHA256([]byte("TC3"+s.Config.SecretKey), []byte(date))
	secretService := hmacSHA256(secretDate, []byte(tencentService))
	secretSigning := hmacSHA256(secretService, []byte("tc3_request"))
	signature := fmt.Sprintf("%x", hmacSHA256(secretSigning, []byte(stringToSign)))
	authorization := fmt.Sprintf("TC3-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s",
		s.Config.AccessKey, credentialScope, signedHeaders, signature)

	data, err := post(s.Config, endpoint, payload, map[string]string{
		"Authorization":  authorization,
		"Content-Type":   "application/json",
		"X-TC-Action":    "SendSms",
		"X-TC-Timestamp": timestamp,
		"X-TC-Version":   tencentVersion,
		"X-TC-Region":    region,
	})
	if err != nil {
		return result, newSendError(TencentSms, "", "", "", err)
	}

	resp, err := parseJSONMap(data)
	if err != nil {
		return result, newSendError(TencentSms, "", "", "", err)
	}
	responseMap, _ := resp["Response"].(map[string]any)
	if responseMap == nil {
		responseMap = resp
	}
	result.RequestId = strVal(responseMap, "RequestId")
	result.Raw = responseMap

	if errObj, ok := responseMap["Error"].(map[string]any); ok {
		result.Code = strVal(errObj, "Code")
		result.Message = strVal(errObj, "Message")
		debugf(s.Config, "短信响应 provider=%s requestId=%s code=%s", TencentSms, result.RequestId, result.Code)
		return result, newSendError(TencentSms, result.Code, result.Message, result.RequestId, nil)
	}

	statuses, _ := responseMap["SendStatusSet"].([]any)
	if len(statuses) == 0 {
		result.Code = "EmptySendStatusSet"
		result.Message = "腾讯云未返回发送状态"
		debugf(s.Config, "短信响应 provider=%s requestId=%s code=%s", TencentSms, result.RequestId, result.Code)
		return result, newSendError(TencentSms, result.Code, result.Message, result.RequestId, nil)
	}

	for _, item := range statuses {
		status, ok := item.(map[string]any)
		if !ok {
			continue
		}
		code := strVal(status, "Code")
		if result.BizId == "" {
			result.BizId = strVal(status, "SerialNo")
		}
		if code != "Ok" {
			result.Code = code
			result.Message = strVal(status, "Message")
			debugf(s.Config, "短信响应 provider=%s requestId=%s code=%s", TencentSms, result.RequestId, result.Code)
			return result, newSendError(TencentSms, result.Code, result.Message, result.RequestId, nil)
		}
	}

	result.Code = "Ok"
	result.Message = "send success"
	debugf(s.Config, "短信响应 provider=%s requestId=%s code=%s", TencentSms, result.RequestId, result.Code)
	return result, nil
}
