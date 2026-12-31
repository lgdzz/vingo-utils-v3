// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/31
// 描述: 阿里云短信驱动
// *****************************************************************************

package sms

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/lgdzz/vingo-utils-v3/vingo"
)

const (
	aliyunDefaultEndpoint = "https://dysmsapi.aliyuncs.com"
	aliyunDefaultRegion   = "cn-hangzhou"
	aliyunVersion         = "2017-05-25"
)

// NewAliYun 创建阿里云短信入口
func NewAliYun(config Config) *Api {
	return &Api{Config: config}
}

// AliYunAdapter 阿里云短信适配器
type AliYunAdapter struct {
	*Config
}

// NewAliYunAdapter 创建阿里云短信适配器
func NewAliYunAdapter(config *Config) *AliYunAdapter {
	return &AliYunAdapter{Config: config}
}

// Send 发送短信（RPC HMAC-SHA1 签名）
func (s AliYunAdapter) Send(option SendOption) (SendResult, error) {
	result := SendResult{Provider: AliyunSms}
	opt, err := resolveOption(s.Config, option)
	if err != nil {
		return result, newSendError(AliyunSms, "", "", "", err)
	}
	if s.Config.AccessKey == "" || s.Config.SecretKey == "" {
		return result, newSendError(AliyunSms, "", "", "", fmt.Errorf("阿里云AccessKey或SecretKey不能为空"))
	}

	endpoint := s.Config.Endpoint
	if endpoint == "" {
		endpoint = aliyunDefaultEndpoint
	}
	region := s.Config.Region
	if region == "" {
		region = aliyunDefaultRegion
	}

	params := url.Values{}
	params.Set("Action", "SendSms")
	params.Set("Version", aliyunVersion)
	params.Set("Format", "JSON")
	params.Set("AccessKeyId", s.Config.AccessKey)
	params.Set("SignatureMethod", "HMAC-SHA1")
	params.Set("SignatureVersion", "1.0")
	params.Set("SignatureNonce", vingo.GetUUID())
	params.Set("Timestamp", time.Now().UTC().Format("2006-01-02T15:04:05Z"))
	params.Set("RegionId", region)
	params.Set("PhoneNumbers", strings.Join(opt.PhoneNumbers, ","))
	params.Set("SignName", opt.SignName)
	params.Set("TemplateCode", opt.TemplateCode)
	params.Set("TemplateParam", templateParamJSON(opt.TemplateParam))
	if opt.OutId != "" {
		params.Set("OutId", opt.OutId)
	}

	canonical := canonicalQueryString(params)
	stringToSign := http.MethodPost + "&" + percentEncode("/") + "&" + percentEncode(canonical)
	signature := hmacSHA1Base64(s.Config.SecretKey+"&", stringToSign)
	body := canonical + "&Signature=" + percentEncode(signature)

	data, err := post(s.Config, endpoint, []byte(body), map[string]string{
		"Content-Type": "application/x-www-form-urlencoded",
	})
	if err != nil {
		return result, newSendError(AliyunSms, "", "", "", err)
	}

	resp, err := parseJSONMap(data)
	if err != nil {
		return result, newSendError(AliyunSms, "", "", "", err)
	}
	result.RequestId = strVal(resp, "RequestId")
	result.BizId = strVal(resp, "BizId")
	result.Code = strVal(resp, "Code")
	result.Message = strVal(resp, "Message")
	result.Raw = resp
	debugf(s.Config, "短信响应 provider=%s requestId=%s code=%s", AliyunSms, result.RequestId, result.Code)

	if result.Code != "OK" {
		return result, newSendError(AliyunSms, result.Code, result.Message, result.RequestId, nil)
	}
	return result, nil
}
