// *****************************************************************************
// 作者: lgdz
// 创建时间: 2025/6/25
// 描述：minio
// *****************************************************************************

package oss

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// NewMinIO 创建MinIO入口
func NewMinIO(config Config) *Api {
	var api = Api{
		Config: config,
	}

	return &api
}

// MinIOAdapter MinIO适配器
type MinIOAdapter struct {
	*Config
	client *minio.Client
}

// NewMinIOAdapter 创建MinIO适配器
func NewMinIOAdapter(config *Config) *MinIOAdapter {

	options := minio.Options{
		Creds:  credentials.NewStaticV4(config.AccessKey, config.SecretKey, ""),
		Secure: config.UseSSL,
	}
	if config.Transport != nil {
		options.Transport = *config.Transport
	}
	client, err := minio.New(config.Endpoint, &options)
	if err != nil {
		panic(fmt.Sprintf("MinIO初始化异常：%v", err.Error()))
	}

	return &MinIOAdapter{Config: config, client: client}
}

// ObjectUrl 获取文件访问地址
func (s MinIOAdapter) ObjectUrl(objectName string) string {
	if strings.HasPrefix(objectName, "http") {
		return objectName
	}
	if s.Config.Private {
		return s.privateUrl(objectName)
	}
	return strings.TrimRight(s.Config.Domain, "/") + "/" + objectName
}

// UploadSign 获取上传签名
func (s MinIOAdapter) UploadSign(objectName string) any {
	policy := minio.NewPostPolicy()
	if err := policy.SetExpires(time.Now().Add(time.Minute * 10)); err != nil {
		panic(fmt.Sprintf("MinIO设置上传有效期失败：%v", err))
	}
	if err := policy.SetKey(objectName); err != nil {
		panic(fmt.Sprintf("MinIO设置上传对象名失败：%v", err))
	}
	if err := policy.SetBucket(s.Config.Bucket); err != nil {
		panic(fmt.Sprintf("MinIO设置上传桶失败：%v", err))
	}
	url, formData, err := s.client.PresignedPostPolicy(context.Background(), policy)

	if err != nil {
		panic(fmt.Sprintf("MinIO生成上传签名失败：%v", err))
	}
	return map[string]any{
		"policy": formData,
		"url":    url.String(),
		"domain": s.Config.Domain,
	}
}

func (s MinIOAdapter) privateUrl(objectName string) string {
	expire := time.Hour * 2
	url, err := s.client.PresignedGetObject(context.Background(), s.Config.Bucket, objectName, expire, nil)
	if err != nil {
		panic(fmt.Sprintf("MinIO生成私有访问地址失败：%v", err))
	}
	return url.String()
}

// Delete 删除文件
func (s MinIOAdapter) Delete(objectName string) error {
	err := s.client.RemoveObject(context.Background(), s.Config.Bucket, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return err
	}
	return nil
}

// UploadBase64 上传base64文件
func (s MinIOAdapter) UploadBase64(objectName string, contentType string, fileBase64 string) {
	data, err := decodeBase64(fileBase64)
	if err != nil {
		panic(fmt.Sprintf("MinIO解析base64数据失败：%v", err))
	}

	// 创建 POST Policy
	policy := minio.NewPostPolicy()
	if err := policy.SetBucket(s.Config.Bucket); err != nil {
		panic(fmt.Sprintf("MinIO设置上传桶失败：%v", err))
	}
	if err := policy.SetKey(objectName); err != nil {
		panic(fmt.Sprintf("MinIO设置上传对象名失败：%v", err))
	}
	if err := policy.SetExpires(time.Now().Add(time.Hour)); err != nil {
		panic(fmt.Sprintf("MinIO设置上传有效期失败：%v", err))
	}
	if err := policy.SetContentType(contentType); err != nil {
		panic(fmt.Sprintf("MinIO设置上传类型失败：%v", err))
	}

	uploadURL, formData, err := s.client.PresignedPostPolicy(context.Background(), policy)
	if err != nil {
		panic(fmt.Sprintf("MinIO生成上传签名失败：%v", err))
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	for k, v := range formData {
		if err := writer.WriteField(k, v); err != nil {
			panic(fmt.Sprintf("MinIO写入上传表单失败：%v", err))
		}
	}

	part, err := writer.CreateFormFile("file", objectName)
	if err != nil {
		panic(fmt.Sprintf("MinIO创建上传文件表单失败：%v", err))
	}

	if _, err = part.Write(data); err != nil {
		panic(fmt.Sprintf("MinIO写入上传文件失败：%v", err))
	}

	if err = writer.Close(); err != nil {
		panic(fmt.Sprintf("MinIO关闭上传表单失败：%v", err))
	}

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, uploadURL.String(), body)
	if err != nil {
		panic(fmt.Sprintf("MinIO创建上传请求失败：%v", err))
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{Timeout: time.Minute}
	if s.Config.Transport != nil {
		client.Transport = *s.Config.Transport
	}
	resp, err := client.Do(req)
	if err != nil {
		panic(fmt.Sprintf("MinIO上传文件失败：%v", err))
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusCreated {
		panic(fmt.Sprintf("MinIO上传文件失败：%s", resp.Status))
	}
}

func (s MinIOAdapter) objectUrl(objectName string) string {
	if strings.HasPrefix(objectName, "http") {
		return objectName
	}
	// 如果有内网地址，则使用内网地址访问（MinIO）
	if s.Config.Intranet != "" {
		intranet := s.Config.Intranet
		if !strings.HasPrefix(intranet, "http://") && !strings.HasPrefix(intranet, "https://") {
			scheme := "http"
			if s.Config.UseSSL {
				scheme = "https"
			}
			intranet = scheme + "://" + intranet
		}
		return strings.TrimRight(intranet, "/") + "/" + s.Config.Bucket + "/" + objectName
	}
	return s.ObjectUrl(objectName)
}

// GetImageBase64 获取图片base64
func (s MinIOAdapter) GetImageBase64(objectName string, timeout ...int) (string, string) {
	return GetImageBase64(s.objectUrl(objectName), timeout...)
}

// GetBase64 获取文件base64
func (s MinIOAdapter) GetBase64(objectName string, timeout ...int) (string, string) {
	return GetBase64(s.objectUrl(objectName), timeout...)
}

// GetBase64NotPrefix 获取文件base64，不包含data前缀
func (s MinIOAdapter) GetBase64NotPrefix(objectName string, timeout ...int) (string, string) {
	return GetBase64NotPrefix(s.objectUrl(objectName), timeout...)
}

// ObjectName 从访问地址提取objectName
func (s MinIOAdapter) ObjectName(objectUrl string) string {
	return ExtractObjectName(objectUrl, s.Config.Bucket)
}

// Client 获取MinIO客户端
func (s MinIOAdapter) Client() any {
	return s.client
}
