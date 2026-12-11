// *****************************************************************************
// 作者: lgdz
// 创建时间: 2025/6/25
// 描述：阿里云
// *****************************************************************************

package oss

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	aliyun "github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
)

// NewAliYun 创建阿里云入口
func NewAliYun(config Config) *Api {
	var api = Api{
		Config: config,
	}

	return &api
}

// AliYunAdapter 阿里云适配器
type AliYunAdapter struct {
	*Config
	client *aliyun.Client
}

// NewAliYunAdapter 创建阿里云适配器
func NewAliYunAdapter(config *Config) *AliYunAdapter {

	// 加载默认配置并设置凭证提供者和区域
	cfg := aliyun.LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewStaticCredentialsProvider(config.AccessKey, config.SecretKey)).
		WithRegion(config.Region)
	if config.Endpoint != "" {
		cfg = cfg.WithEndpoint(config.Endpoint)
	}
	if config.Transport != nil {
		cfg = cfg.WithHttpClient(&http.Client{Transport: *config.Transport})
	}
	client := aliyun.NewClient(cfg)

	return &AliYunAdapter{Config: config, client: client}
}

// ObjectUrl 获取文件访问地址
func (s AliYunAdapter) ObjectUrl(objectName string) string {
	if strings.HasPrefix(objectName, "http") {
		return objectName
	}
	if s.Config.Private {

		result, err := s.client.Presign(context.TODO(), &aliyun.GetObjectRequest{
			Bucket: aliyun.Ptr(s.Config.Bucket),
			Key:    aliyun.Ptr(objectName),
		}, aliyun.PresignExpires(10*time.Minute))
		if err != nil {
			panic(fmt.Sprintf("阿里云生成私有访问地址失败：%v", err))
		}

		return result.URL
	}
	return fmt.Sprintf("%s/%s", strings.TrimRight(s.Config.Domain, "/"), objectName)
}

// UploadSign 获取上传签名
func (s AliYunAdapter) UploadSign(objectName string) any {
	result, err := s.client.Presign(context.TODO(), &aliyun.PutObjectRequest{
		Bucket: aliyun.Ptr(s.Config.Bucket),
		Key:    aliyun.Ptr(objectName),
	},
		aliyun.PresignExpires(10*time.Minute),
	)
	if err != nil {
		panic(fmt.Sprintf("阿里云生成PutObject的预签名地址失败：%v", err))
	}
	return result
}

// Delete 删除文件
func (s AliYunAdapter) Delete(objectName string) error {
	request := &aliyun.DeleteObjectRequest{
		Bucket: aliyun.Ptr(s.Config.Bucket),
		Key:    aliyun.Ptr(objectName),
	}

	// 执行删除对象的操作并处理结果
	result, err := s.client.DeleteObject(context.TODO(), request)
	if err != nil {
		return err
	}
	if s.Config.Debug {
		// 打印删除对象的结果
		log.Printf("删除对象结果：%#v\n", result)
	}
	return nil
}

// UploadBase64 上传base64文件
func (s AliYunAdapter) UploadBase64(objectName string, contentType string, fileBase64 string) {
	data, err := decodeBase64(fileBase64)
	if err != nil {
		panic(fmt.Sprintf("阿里云解析base64数据失败：%v", err))
	}
	request := &aliyun.PutObjectRequest{
		Bucket:      aliyun.Ptr(s.Config.Bucket),
		Key:         aliyun.Ptr(objectName),
		ContentType: aliyun.Ptr(contentType),
		Body:        bytes.NewReader(data),
	}
	if _, err := s.client.PutObject(context.Background(), request); err != nil {
		panic(fmt.Sprintf("阿里云上传base64文件失败：%v", err))
	}
}

// GetImageBase64 获取图片base64
func (s AliYunAdapter) GetImageBase64(objectName string, timeout ...int) (string, string) {
	return GetImageBase64(s.ObjectUrl(objectName), timeout...)
}

// GetBase64 获取文件base64
func (s AliYunAdapter) GetBase64(objectName string, timeout ...int) (string, string) {
	return GetBase64(s.ObjectUrl(objectName), timeout...)
}

// GetBase64NotPrefix 获取文件base64，不包含data前缀
func (s AliYunAdapter) GetBase64NotPrefix(objectName string, timeout ...int) (string, string) {
	return GetBase64NotPrefix(s.ObjectUrl(objectName), timeout...)
}

// ObjectName 从访问地址提取objectName
func (s AliYunAdapter) ObjectName(objectUrl string) string {
	return ExtractObjectName(objectUrl, "")
}

// Client 获取阿里云客户端
func (s AliYunAdapter) Client() any {
	return s.client
}
