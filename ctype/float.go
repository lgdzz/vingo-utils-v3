// *****************************************************************************
// 作者: lgdz
// 创建时间: 2025/6/26
// 描述：
// *****************************************************************************

package ctype

import (
	"strconv"

	"github.com/shopspring/decimal"
)

type Float float64

// Float Float -> float64
func (f Float) Float() float64 {
	return float64(f)
}

// String Float -> string
func (f Float) String() string {
	return strconv.FormatFloat(float64(f), 'f', -1, 64)
}

// Int Float -> int (取整)
func (f Float) Int() int {
	return int(f)
}

// moneyPrecision 金额统一保留的小数位数
const moneyPrecision = int32(2)

// D 将 float64 金额转为 decimal，按两位小数四舍五入消除浮点二进制误差
func D(v float64) decimal.Decimal {
	return decimal.NewFromFloat(v).Round(moneyPrecision)
}

// F 将 decimal 转回 float64 金额，保留两位小数
func F(d decimal.Decimal) float64 {
	f, _ := d.Round(moneyPrecision).Float64()
	return f
}

// Sum 精确求和（正值相加、负值相减），返回保留两位小数的金额
func Sum(values ...float64) float64 {
	total := decimal.Zero
	for _, v := range values {
		total = total.Add(D(v))
	}
	return F(total)
}

// Add 精确相加
func Add(a, b float64) float64 {
	return Sum(a, b)
}

// Sub 精确相减
func Sub(a, b float64) float64 {
	return Sum(a, -b)
}

// Inc 将 v 精确累加到 target，用于替代 target += v
func Inc(target *float64, v float64) {
	*target = Sum(*target, v)
}
