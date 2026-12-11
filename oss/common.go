// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/5/13
// 描述：
// *****************************************************************************

package oss

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/lgdzz/vingo-utils-v3/request"
	"github.com/lgdzz/vingo-utils-v3/vingo"
)

// GetImageBase64 获取图片base64
func GetImageBase64(addr string, timeout ...int) (string, string) {
	return GetBase64(addr, timeout...)
}

// GetBase64 获取文件base64，包含data前缀
func GetBase64(addr string, timeout ...int) (string, string) {
	return getBase64(addr, true, timeout...)
}

// GetBase64NotPrefix 获取文件base64，不包含data前缀
func GetBase64NotPrefix(addr string, timeout ...int) (string, string) {
	return getBase64(addr, false, timeout...)
}

func getBase64(addr string, hasPrefix bool, timeout ...int) (string, string) {
	t := vingo.Of(60)
	if len(timeout) > 0 {
		t = vingo.Of(timeout[0])
	}

	u, err := url.Parse(addr)
	if err != nil {
		panic(fmt.Sprintf("文件地址解析失败：%v", err))
	}
	query := u.Query()
	if !isSignedQuery(query) {
		query.Set("_t", strconv.FormatInt(time.Now().UnixNano(), 10))
		u.RawQuery = query.Encode()
	}

	data, resp := request.Get(u.String(), request.Option{Timeout: t})
	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprintf("获取文件失败：HTTP状态码 %d", resp.StatusCode))
	}
	mimeType := resp.Header.Get("Content-Type")
	base64Str := base64.StdEncoding.EncodeToString(data)
	if hasPrefix {
		return "data:" + mimeType + ";base64," + base64Str, mimeType
	}
	return base64Str, mimeType
}

// isSignedQuery 判断地址是否带有签名参数，签名地址不能追加时间戳参数
func isSignedQuery(query url.Values) bool {
	for key := range query {
		lower := strings.ToLower(key)
		switch lower {
		case "signature", "ossaccesskeyid", "expires", "signatureversion", "security-token", "token", "e":
			return true
		}
		if strings.HasPrefix(lower, "x-amz-") || strings.HasPrefix(lower, "x-oss-") || strings.HasPrefix(lower, "x-qiniu-") {
			return true
		}
	}
	return false
}

// stripBase64Prefix 去掉base64数据的data前缀
func stripBase64Prefix(fileBase64 string) string {
	if strings.HasPrefix(fileBase64, "data:") {
		if index := strings.Index(fileBase64, ","); index >= 0 {
			return fileBase64[index+1:]
		}
	}
	return fileBase64
}

// decodeBase64 解码base64数据，兼容data前缀
func decodeBase64(fileBase64 string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(stripBase64Prefix(fileBase64))
}

// ExtractObjectName 从文件地址提取objectName
func ExtractObjectName(objectUrl string, bucket string) string {
	u, err := url.Parse(objectUrl)
	if err != nil {
		panic(fmt.Sprintf("文件地址提取objectName错误：%v", err.Error()))
	}

	// 去掉开头 /
	path := strings.TrimPrefix(u.Path, "/")

	// 去掉 bucket（minio需要）
	if bucket != "" {
		prefix := bucket + "/"
		path = strings.TrimPrefix(path, prefix)
	}

	// URL 解码
	res, err := url.PathUnescape(path)
	if err != nil {
		panic(fmt.Sprintf("文件地址提取objectName错误：%v", err.Error()))
	}

	return res
}
