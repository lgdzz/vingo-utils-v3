package ctype

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"

	"github.com/lgdzz/vingo-utils-v3/vingo"
)

// Name 名称类型，自动清理所有空白字符。
type Name string

// Set 设置名称，并自动清理空白字符。
func (s *Name) Set(v string) {
	*s = Name(vingo.Normalize(v))
}

// UnmarshalJSON JSON 反序列化：接收时清理空白字符。
func (s *Name) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	s.Set(str)
	return nil
}

// MarshalJSON JSON 序列化：返回时清理空白字符。
func (s Name) MarshalJSON() ([]byte, error) {
	return json.Marshal(vingo.Normalize(string(s)))
}

// UnmarshalParam Gin 参数绑定：处理 query、path 等字符串参数。
func (s *Name) UnmarshalParam(param string) error {
	s.Set(param)
	return nil
}

// Value GORM / database/sql 入库：清理空白字符。
func (s Name) Value() (driver.Value, error) {
	return vingo.Normalize(string(s)), nil
}

// Scan GORM / database/sql 出库：读取时清理空白字符。
func (s *Name) Scan(value any) error {
	if value == nil {
		*s = ""
		return nil
	}

	switch v := value.(type) {
	case string:
		s.Set(v)
	case []byte:
		s.Set(string(v))
	default:
		return fmt.Errorf("ctype.Name: unsupported Scan type %T", value)
	}

	return nil
}

// String 返回清理后的名称。
func (s Name) String() string {
	return vingo.Normalize(string(s))
}

// GoString 便于调试输出。
func (s Name) GoString() string {
	return s.String()
}
