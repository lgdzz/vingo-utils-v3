// *****************************************************************************
// 作者: lgdz
// 创建时间: 2025/6/25
// 描述：七牛云
// *****************************************************************************

package oss

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/qiniu/go-sdk/v7/storage"
	"github.com/qiniu/go-sdk/v7/storagev2/credentials"
	"github.com/qiniu/go-sdk/v7/storagev2/http_client"
	"github.com/qiniu/go-sdk/v7/storagev2/objects"
	"github.com/qiniu/go-sdk/v7/storagev2/uptoken"
)

// NewQiNiu 创建七牛云入口
func NewQiNiu(config Config) *Api {
	var api = Api{
		Config: config,
	}

	return &api
}

// QiNiuAdapter 七牛云适配器
type QiNiuAdapter struct {
	*Config

	mac     *credentials.Credentials
	manager *objects.Bucket
}

// NewQiNiuAdapter 创建七牛云适配器
func NewQiNiuAdapter(config *Config) *QiNiuAdapter {
	mac := credentials.NewCredentials(config.AccessKey, config.SecretKey)
	manager := objects.NewObjectsManager(&objects.ObjectsManagerOptions{
		Options: http_client.Options{Credentials: mac},
	}).Bucket(config.Bucket)
	return &QiNiuAdapter{Config: config, mac: mac, manager: manager}
}

// ObjectUrl 获取文件访问地址
func (s QiNiuAdapter) ObjectUrl(objectName string) string {
	if strings.HasPrefix(objectName, "http") {
		return objectName
	}
	if s.Config.Private {
		return storage.MakePrivateURL(s.newMac(), s.Domain, objectName, 3600)
	}
	return storage.MakePublicURL(s.Config.Domain, objectName)
}

// UploadSign 获取上传凭证
func (s QiNiuAdapter) UploadSign(objectName string) any {

	var expiry = 1 * time.Hour

	putPolicy, err := uptoken.NewPutPolicy(s.Config.Bucket, time.Now().Add(expiry))
	if err != nil {
		panic(fmt.Sprintf("七牛云生成上传策略失败：%v", err))
	}
	upToken, err := uptoken.NewSigner(putPolicy, s.newMac()).GetUpToken(context.Background())
	if err != nil {
		panic(fmt.Sprintf("七牛云生成上传凭证失败：%v", err))
	}

	return upToken
}

// Delete 删除文件
func (s QiNiuAdapter) Delete(objectName string) error {
	err := s.bucketManager().Object(objectName).Delete().Call(context.Background())
	if err != nil {
		return err
	}
	return nil
}

func (s QiNiuAdapter) newMac() *credentials.Credentials {
	if s.mac == nil {
		s.mac = credentials.NewCredentials(s.Config.AccessKey, s.Config.SecretKey)
	}
	return s.mac
}

func (s QiNiuAdapter) bucketManager() *objects.Bucket {
	if s.manager == nil {
		objectsManager := objects.NewObjectsManager(&objects.ObjectsManagerOptions{
			Options: http_client.Options{Credentials: s.newMac()},
		})
		s.manager = objectsManager.Bucket(s.Config.Bucket)
	}
	return s.manager
}

// UploadBase64 上传base64文件
func (s QiNiuAdapter) UploadBase64(objectName string, contentType string, fileBase64 string) {
	putPolicy, err := uptoken.NewPutPolicyWithKey(s.Config.Bucket, objectName, time.Now().Add(time.Hour))
	if err != nil {
		panic(fmt.Sprintf("七牛云生成上传策略失败：%v", err))
	}
	upToken, err := uptoken.NewSigner(putPolicy, s.newMac()).GetUpToken(context.Background())
	if err != nil {
		panic(fmt.Sprintf("七牛云生成上传凭证失败：%v", err))
	}

	var ret storage.PutRet
	extra := &storage.Base64PutExtra{MimeType: contentType}
	if err := storage.NewBase64Uploader(storage.NewConfig()).Put(context.Background(), &ret, upToken, objectName, []byte(stripBase64Prefix(fileBase64)), extra); err != nil {
		panic(fmt.Sprintf("七牛云上传base64文件失败：%v", err))
	}
}

// GetImageBase64 获取图片base64
func (s QiNiuAdapter) GetImageBase64(objectName string, timeout ...int) (string, string) {
	return GetImageBase64(s.ObjectUrl(objectName), timeout...)
}

// GetBase64 获取文件base64
func (s QiNiuAdapter) GetBase64(objectName string, timeout ...int) (string, string) {
	return GetBase64(s.ObjectUrl(objectName), timeout...)
}

// GetBase64NotPrefix 获取文件base64，不包含data前缀
func (s QiNiuAdapter) GetBase64NotPrefix(objectName string, timeout ...int) (string, string) {
	return GetBase64NotPrefix(s.ObjectUrl(objectName), timeout...)
}

// ObjectName 从访问地址提取objectName
func (s QiNiuAdapter) ObjectName(objectUrl string) string {
	return ExtractObjectName(objectUrl, "")
}

// Client 获取七牛云客户端
func (s QiNiuAdapter) Client() any {
	return map[string]any{
		"mac":     s.newMac(),
		"manager": s.bucketManager(),
	}
}
