// *****************************************************************************
// 作者: lgdz
// 创建时间: 2025/6/25
// 描述：配置文件
// *****************************************************************************

package db

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

const (
	Asc  = "ASC"
	Desc = "DESC"
)

// PlanCacheModeAuto 使用数据库默认预编译计划模式
const PlanCacheModeAuto = "auto"

// PlanCacheModeForceCustom 强制每次执行生成自定义预编译计划
const PlanCacheModeForceCustom = "force_custom_plan"

// PlanCacheModeForceGeneric 强制复用通用预编译计划
const PlanCacheModeForceGeneric = "force_generic_plan"

type Config struct {
	Host           string            `yaml:"host" json:"host"`
	Port           string            `yaml:"port" json:"port"`
	Dbname         string            `yaml:"dbname" json:"dbname"`
	Schema         string            `yaml:"schema" json:"schema"`
	Username       string            `yaml:"username" json:"username"`
	Password       string            `yaml:"password" json:"password"`
	Charset        string            `yaml:"charset" json:"charset"`
	ConnectTimeout int               `yaml:"connectTimeout" json:"connectTimeout"`
	MaxIdleConns   int               `yaml:"maxIdleConns" json:"maxIdleConns"`
	MaxOpenConns   int               `yaml:"maxOpenConns" json:"maxOpenConns"`
	Driver         string            `yaml:"driver" json:"driver"`               // 驱动：mysql、kingbase、openGauss
	Mode           string            `yaml:"mode" json:"mode"`                   // 兼容模式：可选
	Secret         string            `yaml:"secret" json:"secret"`               // ciphertext类型字段key
	PlanCacheMode  string            `yaml:"planCacheMode" json:"planCacheMode"` // PG系预编译计划模式：force_custom_plan(默认)、auto、force_generic_plan
	Debug          bool              `yaml:"debug" json:"debug"`
	InitAfter      func(tx *gorm.DB) `json:"-"` // 初始化之后
}

// pgDsn 构造 PostgreSQL 系连接串，并按配置追加预编译计划模式
func (s *Config) pgDsn(searchPath string) string {
	mode := strings.ToLower(strings.TrimSpace(s.PlanCacheMode))
	if mode == "" {
		mode = PlanCacheModeForceCustom
	}

	var option string
	switch mode {
	case PlanCacheModeAuto:
	case PlanCacheModeForceCustom, PlanCacheModeForceGeneric:
		option = fmt.Sprintf(" options='-c plan_cache_mode=%s'", mode)
	default:
		panic("数据库配置错误：planCacheMode 仅支持 auto、force_custom_plan、force_generic_plan")
	}

	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable search_path=%s connect_timeout=%d TimeZone=Asia/Shanghai%s", s.Host, s.Port, s.Username, s.Password, s.Dbname, searchPath, s.ConnectTimeout, option)
}

func (s *Config) StringValue(value *string, defaultValue string) {
	if *value == "" {
		*value = defaultValue
	}
}

func (s *Config) IntValue(value *int, defaultValue int) {
	if *value == 0 {
		*value = defaultValue
	}
}
