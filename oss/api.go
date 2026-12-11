// *****************************************************************************
// 作者: lgdz
// 创建时间: 2025/6/25
// 描述：
// *****************************************************************************

package oss

// Api 对象存储入口
type Api struct {
	Config Config
	Adapter
}

const (
	// MinioOss MinIO驱动
	MinioOss = "minio"
	// QiniuOss 七牛云驱动
	QiniuOss = "qiniu"
	// AliyunOss 阿里云驱动
	AliyunOss = "aliyun"
)

// NewOSS 根据驱动创建对象存储实例
func NewOSS(config Config) *Api {
	var api *Api
	switch config.Driver {
	case MinioOss:
		api = NewMinIO(config)
		api.Adapter = NewMinIOAdapter(&api.Config)
	case QiniuOss:
		api = NewQiNiu(config)
		api.Adapter = NewQiNiuAdapter(&api.Config)
	case AliyunOss:
		api = NewAliYun(config)
		api.Adapter = NewAliYunAdapter(&api.Config)
	default:
		panic("oss驱动不存在")
	}
	return api
}
