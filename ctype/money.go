package ctype

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/shopspring/decimal"
)

// Money 金额类型
type Money float64

var cnNums = [...]string{"零", "壹", "贰", "叁", "肆", "伍", "陆", "柒", "捌", "玖"}
var cnIntUnits = [...]string{"", "拾", "佰", "仟"}
var cnIntRadice = [...]string{"", "万", "亿", "兆"}
var cnDecUnits = [...]string{"角", "分"}

// Round 保留两位小数
func (m Money) Round() Money {
	return Money(F(D(float64(m))))
}

// Value 入库前按两位小数取整，返回 float64
func (m Money) Value() (driver.Value, error) {
	return F(D(float64(m))), nil
}

// Scan 从数据库读取金额，兼容数值与字符串，按两位小数取整
func (m *Money) Scan(value any) error {
	if value == nil {
		*m = 0
		return nil
	}
	var d decimal.Decimal
	switch v := value.(type) {
	case float64:
		d = D(v)
	case float32:
		d = D(float64(v))
	case int:
		d = decimal.NewFromInt(int64(v))
	case int64:
		d = decimal.NewFromInt(v)
	case string:
		d = parseMoneyDecimal(strings.TrimSpace(v))
	case []byte:
		d = parseMoneyDecimal(strings.TrimSpace(string(v)))
	default:
		panic(fmt.Sprintf("Money.Scan 不支持的类型: %T", value))
	}
	*m = Money(F(d))
	return nil
}

// parseMoneyDecimal 解析金额字符串，空串按 0 处理
func parseMoneyDecimal(text string) decimal.Decimal {
	if text == "" {
		return decimal.Zero
	}
	d, err := decimal.NewFromString(text)
	if err != nil {
		panic(fmt.Sprintf("Money.Scan 金额格式错误: %v", err))
	}
	return d
}

// MarshalJSON 输出保留两位小数的 JSON 数字，如 12.30
func (m Money) MarshalJSON() ([]byte, error) {
	return []byte(D(float64(m)).StringFixed(2)), nil
}

// UnmarshalJSON 兼容数字和字符串输入，按两位小数取整
func (m *Money) UnmarshalJSON(data []byte) error {
	text := strings.TrimSpace(string(data))
	if text == "null" || text == `""` || text == "" {
		*m = 0
		return nil
	}
	if strings.HasPrefix(text, `"`) {
		var s string
		if err := json.Unmarshal(data, &s); err != nil {
			return err
		}
		text = strings.TrimSpace(s)
	}
	if text == "" {
		*m = 0
		return nil
	}
	d, err := decimal.NewFromString(text)
	if err != nil {
		return fmt.Errorf("Money.UnmarshalJSON 金额格式错误: %v", err)
	}
	*m = Money(F(d))
	return nil
}

// Format 格式化显示，如：1,234.56
func (m Money) Format() string {
	val := m.Round()
	s := fmt.Sprintf("%.2f", val)
	parts := strings.Split(s, ".")
	intPart := parts[0]
	decPart := parts[1]

	// 插入千位逗号
	var sb strings.Builder
	n := len(intPart)
	for i, ch := range intPart {
		if i > 0 && (n-i)%3 == 0 {
			sb.WriteByte(',')
		}
		sb.WriteRune(ch)
	}
	return sb.String() + "." + decPart
}

// FormatWithSymbol 带货币符号，如 ￥1,234.56
func (m Money) FormatWithSymbol(symbol string) string {
	return symbol + m.Format()
}

// IsZero 判断金额是否为零
func (m Money) IsZero() bool {
	return float64(m) == 0
}

// ToChinese 金额转大写中文
func (m Money) ToChinese() string {
	val := m.Round()
	if val == 0 {
		return "零元整"
	}

	s := fmt.Sprintf("%.2f", val)
	parts := strings.Split(s, ".")
	integerPart := parts[0]
	decimalPart := parts[1]

	var result strings.Builder
	zeroCount := 0
	intLen := len(integerPart)

	// 整数部分
	for i := 0; i < intLen; i++ {
		p := intLen - i - 1
		num := integerPart[i] - '0'
		unitPos := p % 4
		radicePos := p / 4

		if num == 0 {
			zeroCount++
		} else {
			if zeroCount > 0 {
				result.WriteString("零")
			}
			result.WriteString(cnNums[num])
			result.WriteString(cnIntUnits[unitPos])
			zeroCount = 0
		}

		if unitPos == 0 && zeroCount < 4 {
			result.WriteString(cnIntRadice[radicePos])
		}
	}

	result.WriteString("元")

	// 小数部分
	jiao := decimalPart[0] - '0'
	fen := decimalPart[1] - '0'
	if jiao == 0 && fen == 0 {
		result.WriteString("整")
	} else {
		if jiao > 0 {
			result.WriteString(cnNums[jiao])
			result.WriteString(cnDecUnits[0])
		}
		if fen > 0 {
			result.WriteString(cnNums[fen])
			result.WriteString(cnDecUnits[1])
		}
	}

	return result.String()
}

// Add 精确加上 v，返回新的 Money，支持链式调用
func (m Money) Add(v float64) Money {
	return Money(Sum(float64(m), v))
}

// Sub 精确减去 v，返回新的 Money，支持链式调用
func (m Money) Sub(v float64) Money {
	return Money(Sum(float64(m), -v))
}
