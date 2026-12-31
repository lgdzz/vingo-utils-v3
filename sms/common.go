// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/31
// 描述: 公共签名、HTTP与参数处理
// *****************************************************************************

package sms

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const defaultHTTPTimeout = 15 * time.Second

// resolveOption 归一化发送请求参数，缺失项回退到默认配置
func resolveOption(config *Config, option SendOption) (SendOption, error) {
	phones := make([]string, 0, len(option.PhoneNumbers))
	for _, phone := range option.PhoneNumbers {
		phone = strings.TrimSpace(phone)
		if phone != "" {
			phones = append(phones, phone)
		}
	}
	if len(phones) == 0 {
		return option, errors.New("手机号不能为空")
	}
	option.PhoneNumbers = phones

	if option.SignName == "" {
		option.SignName = config.SignName
	}
	if option.TemplateCode == "" {
		option.TemplateCode = config.TemplateCode
	}
	if option.SignName == "" {
		return option, errors.New("短信签名不能为空")
	}
	if option.TemplateCode == "" {
		return option, errors.New("短信模板不能为空")
	}
	if option.TemplateParam == nil {
		option.TemplateParam = map[string]string{}
	}
	return option, nil
}

// newSendError 构造统一短信发送失败错误
func newSendError(provider, code, message, requestId string, err error) error {
	return &SendError{
		Provider:  provider,
		Code:      code,
		Message:   message,
		RequestId: requestId,
		Err:       err,
	}
}

// post 发送原始HTTP请求并返回响应体
func post(config *Config, endpoint string, body []byte, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	client := &http.Client{Timeout: defaultHTTPTimeout}
	if config.Transport != nil {
		client.Transport = *config.Transport
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return data, fmt.Errorf("HTTP状态码 %d：%s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return data, nil
}

// parseJSONMap 解析JSON对象响应
func parseJSONMap(data []byte) (map[string]any, error) {
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// strVal 按顺序取字符串字段，兼容JSON数值
func strVal(m map[string]any, keys ...string) string {
	if m == nil {
		return ""
	}
	for _, key := range keys {
		val, ok := m[key]
		if !ok || val == nil {
			continue
		}
		switch v := val.(type) {
		case string:
			return v
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64)
		case bool:
			return strconv.FormatBool(v)
		default:
			return fmt.Sprint(v)
		}
	}
	return ""
}

// percentEncode 按 RFC3986 对参数做 URL 编码
func percentEncode(s string) string {
	var buf strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			c == '-' || c == '_' || c == '.' || c == '~' {
			buf.WriteByte(c)
		} else {
			fmt.Fprintf(&buf, "%%%02X", c)
		}
	}
	return buf.String()
}

// canonicalQueryString 构造按参数名排序的编码查询串（阿里云 RPC）
func canonicalQueryString(values url.Values) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		for _, value := range values[key] {
			pairs = append(pairs, percentEncode(key)+"="+percentEncode(value))
		}
	}
	return strings.Join(pairs, "&")
}

// sortedQueryString 构造按参数名排序的原始查询串（天翼云 EOP）
func sortedQueryString(endpoint string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	values := u.Query()
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		for _, value := range values[key] {
			pairs = append(pairs, key+"="+value)
		}
	}
	return strings.Join(pairs, "&"), nil
}

// hmacSHA1Base64 使用 HMAC-SHA1 计算签名并做 Base64 编码（阿里云）
func hmacSHA1Base64(key, data string) string {
	mac := hmac.New(sha1.New, []byte(key))
	mac.Write([]byte(data))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// hmacSHA256 使用 HMAC-SHA256 计算签名（腾讯云、天翼云）
func hmacSHA256(key, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}

// sha256Hex 计算 SHA256 摘要的十六进制字符串
func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// templateParamJSON 将模板变量编码为JSON字符串（阿里云、天翼云）
func templateParamJSON(params map[string]string) string {
	if len(params) == 0 {
		return "{}"
	}
	data, err := json.Marshal(params)
	if err != nil {
		return "{}"
	}
	return string(data)
}

// sortedTemplateParams 将模板变量按 key 排序后输出值列表（腾讯云按 ${1}、${2} 顺序）
func sortedTemplateParams(params map[string]string) []string {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		ni, erri := strconv.Atoi(keys[i])
		nj, errj := strconv.Atoi(keys[j])
		if erri == nil && errj == nil {
			return ni < nj
		}
		if erri == nil {
			return true
		}
		if errj == nil {
			return false
		}
		return keys[i] < keys[j]
	})

	values := make([]string, 0, len(keys))
	for _, key := range keys {
		values = append(values, params[key])
	}
	return values
}

// debugf 按配置输出调试日志，仅打印非敏感摘要信息
func debugf(config *Config, format string, args ...any) {
	if config != nil && config.Debug {
		log.Printf(format, args...)
	}
}
