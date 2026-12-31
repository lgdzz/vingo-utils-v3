// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/31
// 描述: 天翼云短信驱动
// *****************************************************************************

package sms

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/lgdzz/vingo-utils-v3/vingo"
)

const tianyiDefaultEndpoint = "https://sms-global.ctapi.ctyun.cn/ctcloud/maas/v1"

// NewTianyi 创建天翼云短信入口
func NewTianyi(config Config) *Api {
	return &Api{Config: config}
}

// TianyiAdapter 天翼云短信适配器
type TianyiAdapter struct {
	*Config
}

// NewTianyiAdapter 创建天翼云短信适配器
func NewTianyiAdapter(config *Config) *TianyiAdapter {
	return &TianyiAdapter{Config: config}
}

// Send 发送短信（EOP 签名），天翼云按单手机号发送并聚合结果
func (s TianyiAdapter) Send(option SendOption) (SendResult, error) {
	result := SendResult{Provider: TianyiSms}
	opt, err := resolveOption(s.Config, option)
	if err != nil {
		return result, newSendError(TianyiSms, "", "", "", err)
	}
	if s.Config.AccessKey == "" || s.Config.SecretKey == "" {
		return result, newSendError(TianyiSms, "", "", "", fmt.Errorf("天翼云AccessKey或SecurityKey不能为空"))
	}

	endpoint := s.Config.Endpoint
	if endpoint == "" {
		endpoint = tianyiDefaultEndpoint
	}
	queryStr, err := sortedQueryString(endpoint)
	if err != nil {
		return result, newSendError(TianyiSms, "", "", "", err)
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return result, newSendError(TianyiSms, "", "", "", fmt.Errorf("天翼云接口地址无效：%s", endpoint))
	}
	u.RawQuery = queryStr
	endpoint = u.String()

	requestIds := make([]string, 0, len(opt.PhoneNumbers))
	lastResp := map[string]any{}

	for _, phone := range opt.PhoneNumbers {
		bodyMap := map[string]any{
			"action":        "SendSms",
			"signName":      opt.SignName,
			"phoneNumber":   phone,
			"templateCode":  opt.TemplateCode,
			"templateParam": templateParamJSON(opt.TemplateParam),
		}
		if opt.OutId != "" {
			bodyMap["sessionId"] = opt.OutId
		}
		payload, err := json.Marshal(bodyMap)
		if err != nil {
			return result, newSendError(TianyiSms, "", "", strings.Join(requestIds, ","), err)
		}

		eopDate := time.Now().UTC().Format("20060102T150405Z")
		requestId := vingo.GetUUID()
		headerStr := "ctyun-eop-request-id:" + requestId + "\neop-date:" + eopDate + "\n"
		signStr := headerStr + "\n" + queryStr + "\n" + sha256Hex(payload)

		ktime := hmacSHA256([]byte(s.Config.SecretKey), []byte(eopDate))
		kAk := hmacSHA256(ktime, []byte(s.Config.AccessKey))
		kdate := hmacSHA256(kAk, []byte(eopDate[:8]))
		signature := base64.StdEncoding.EncodeToString(hmacSHA256(kdate, []byte(signStr)))
		authorization := fmt.Sprintf("%s Headers=ctyun-eop-request-id;eop-date Signature=%s", s.Config.AccessKey, signature)

		data, err := post(s.Config, endpoint, payload, map[string]string{
			"Content-Type":         "application/json",
			"ctyun-eop-request-id": requestId,
			"eop-date":             eopDate,
			"Eop-Authorization":    authorization,
		})
		if err != nil {
			return result, newSendError(TianyiSms, "", "", strings.Join(requestIds, ","), err)
		}

		resp, err := parseJSONMap(data)
		if err != nil {
			return result, newSendError(TianyiSms, "", "", strings.Join(requestIds, ","), err)
		}
		code := strVal(resp, "code", "Code")
		message := strVal(resp, "message", "Message")
		respRequestId := strVal(resp, "requestId", "RequestId")
		if respRequestId == "" {
			respRequestId = requestId
		}
		requestIds = append(requestIds, respRequestId)
		lastResp = resp
		debugf(s.Config, "短信响应 provider=%s requestId=%s code=%s", TianyiSms, respRequestId, code)

		if code != "OK" {
			result.RequestId = strings.Join(requestIds, ",")
			result.Code = code
			result.Message = message
			result.Raw = resp
			return result, newSendError(TianyiSms, code, message, result.RequestId, nil)
		}
	}

	result.RequestId = strings.Join(requestIds, ",")
	result.Code = "OK"
	result.Message = "success"
	result.Raw = lastResp
	return result, nil
}
