// *****************************************************************************
// 作者: lgdz
// 创建时间: 2025/6/27
// 描述：
// *****************************************************************************

package vingo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/duke-git/lancet/v2/convertor"
	"github.com/duke-git/lancet/v2/formatter"
	"github.com/google/uuid"
	"github.com/mozillazg/go-pinyin"
)

// Print 格式化打印输出
func Print(content any) {
	result, _ := formatter.Pretty(content)
	fmt.Println(result)
}

// Of 返回传入参数的指针
func Of[T any](v T) *T {
	return &v
}

func GoSafe(fn func()) {
	go func() {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("[PANIC] %v\n%s", r, debug.Stack())
			}
		}()
		fn()
	}()
}

// GetModuleName 获取当前项目模块名称(mod-name)
func GetModuleName() (name string) {
	// 获取当前项目的根目录路径
	rootDir, err := os.Getwd()
	if err != nil {
		fmt.Println("无法获取当前目录路径：", err)
		return
	}

	// 执行go mod命令获取模块名称
	cmd := exec.Command("go", "list", "-m")
	cmd.Dir = rootDir
	output, err := cmd.Output()
	if err != nil {
		fmt.Println("无法获取模块名称：", err)
		return
	}

	// 解析输出结果，获取模块名称
	name = strings.TrimSpace(string(output))

	return
}

// SY 三元运算
func SY[T any](condition bool, trueValue T, falseValue T) T {
	if condition {
		return trueValue
	} else {
		return falseValue
	}
}

// GetCurrentFunctionName 获取当前函数名
func GetCurrentFunctionName() string {
	pc, _, _, _ := runtime.Caller(1)
	currentFunction := runtime.FuncForPC(pc).Name()
	return currentFunction
}

// GetUUID 生成UUID
func GetUUID() string {
	return uuid.NewString()
}

// RandomString 生成随机字符串
func RandomString(length int) string {
	letters := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]rune, length)
	for i := range b {
		b[i] = letters[r.Intn(len(letters))]
	}
	return string(b)
}

// RandomNumber 生成随机数
func RandomNumber(length int) string {
	digits := []rune("0123456789")
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	b := make([]rune, length)
	for i := range b {
		b[i] = digits[r.Intn(len(digits))]
	}
	return string(b)
}

// OrderNo 生成按时间+随机数的单号
func OrderNo(length int, check func(string) bool) string {
	if length <= 14 {
		panic("编号长度不少于15位")
	}
	orderNo := fmt.Sprintf("%v%v", time.Now().Format("20060102150405"), RandomNumber(length-14))
	if check != nil && check(orderNo) {
		// 已存在，重新生成
		return OrderNo(length, check)
	}
	return strings.ToUpper(orderNo)
}

// OrderNoPrefix 生成按时间+随机数的单号
func OrderNoPrefix(prefix string, length int, check func(string) bool) string {
	if length <= 14 {
		panic("编号长度不少于15位")
	}
	orderNo := fmt.Sprintf("%v%v%v", prefix, time.Now().Format("20060102150405"), RandomNumber(length-14))
	if check != nil && check(orderNo) {
		// 已存在，重新生成
		return OrderNo(length, check)
	}
	return strings.ToUpper(orderNo)
}

// ComputeGrowRate 增长率计算
// now 现在值
// prev 过去值
func ComputeGrowRate(now float64, prev float64) string {
	if now == prev {
		return "0.00"
	} else if prev == 0 {
		return "-"
	} else {
		return fmt.Sprintf("%.2f", ((now - prev) / prev * 100))
	}
}

// Convert 结构类型转换
func Convert[T any](input any) T {
	var out T
	data, err := json.Marshal(input)
	if err != nil {
		panic(fmt.Sprintf("marshal error: %v", err))
	}
	if err = json.Unmarshal(data, &out); err != nil {
		panic(fmt.Sprintf("unmarshal error: %v", err))
	}
	return out
}

// JsonToString 结构体转字符串
func JsonToString(data any) string {
	output, err := json.Marshal(data)
	if err != nil {
		panic(err.Error())
	}
	return string(output)
}

func JsonToStringRaw(v any) string {
	var buf bytes.Buffer

	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)

	if err := encoder.Encode(v); err != nil {
		panic(err.Error())
	}

	return strings.TrimSuffix(buf.String(), "\n")
}

// StringToJson 字符串转结构体
func StringToJson(data string, output any) {
	err := json.Unmarshal([]byte(data), &output)
	if err != nil {
		panic(err.Error())
	}
}

func ToInt(value any) int {
	return int(ToInt64(value))
}

func ToInt64(value any) int64 {
	v, _ := convertor.ToInt(value)
	return v
}

func ToUint(value any) uint {
	return uint(ToInt64(value))
}

func ToFloat(value any) float64 {
	v, _ := convertor.ToFloat(value)
	return v
}

func ToBool(value string) bool {
	v, _ := convertor.ToBool(value)
	return v
}

func ToBase64(value any) string {
	return convertor.ToStdBase64(value)
}

func ToUrlBase64(value any) string {
	return convertor.ToUrlBase64(value)
}

func ToString(value any) string {
	return convertor.ToString(value)
}

func ToMap[T any, K comparable, V any](array []T, iteratee func(T) (K, V)) map[K]V {
	return convertor.ToMap(array, iteratee)
}

func StringToInt(s []string) []int {
	data := make([]int, len(s))
	for i, v := range s {
		data[i] = ToInt(v)
	}
	return data
}

func IntToString(s []int) []string {
	data := make([]string, len(s))
	for i, v := range s {
		data[i] = ToString(v)
	}
	return data
}

// FormatBytes 将字节转换为可读文本
func FormatBytes(size int64, precision int) string {
	units := []string{"B", "KB", "MB", "GB", "TB", "PB"}
	i := 0
	fsize := big.NewFloat(float64(size))
	for fsize.Cmp(big.NewFloat(1024)) >= 0 && i < 6 {
		fsize.Quo(fsize, big.NewFloat(1024))
		i++
	}
	format := fmt.Sprintf("%%.%df %%s", precision)
	return fmt.Sprintf(format, fsize, units[i])
}

// Pinyin 拼音
func Pinyin(text string) string {
	a := pinyin.NewArgs()
	a.Style = pinyin.Normal // 不带声调，也可以用 pinyin.Tone 等其他风格

	py := pinyin.Pinyin(text, a)

	// 拼接成字符串，_分隔
	arr := make([]string, 0)
	for _, syllables := range py {
		if len(syllables) > 0 {
			arr = append(arr, syllables[0])
		}
	}
	return strings.Join(arr, "_")
}

// PinyinInitial 拼音首字母
func PinyinInitial(text string) string {
	a := pinyin.NewArgs()
	a.Style = pinyin.FirstLetter
	result := pinyin.Pinyin(text, a)
	var initials string
	for _, item := range result {
		initials += item[0]
	}
	return initials
}

// SafeDivision 安全除法（验证被除数为0的情况）
func SafeDivision(left float64, right float64) float64 {
	if right == 0 {
		return 0
	}
	return left / right
}

// DiffSlice 返回 oldSlice 中存在，但 newSlice 中不存在的元素
func DiffSlice[T comparable](oldSlice, newSlice []T) []T {
	if len(oldSlice) == 0 {
		return nil
	}

	// 构建 newSlice 的 set
	newSet := make(map[T]struct{}, len(newSlice))
	for _, v := range newSlice {
		newSet[v] = struct{}{}
	}

	// 找差集
	result := make([]T, 0)
	for _, v := range oldSlice {
		if _, ok := newSet[v]; !ok {
			result = append(result, v)
		}
	}

	return result
}

// DiffByFunc 返回 oldList 中存在，但 newList 中不存在的指定字段元素
func DiffByFunc[T any, K comparable](oldList, newList []T, keyFunc func(T) K) []K {
	newSet := make(map[K]struct{}, len(newList))

	for _, v := range newList {
		newSet[keyFunc(v)] = struct{}{}
	}

	result := make([]K, 0)
	for _, v := range oldList {
		key := keyFunc(v)
		if _, ok := newSet[key]; !ok {
			result = append(result, key)
		}
	}

	return result
}

// FillTimeSeries 补齐时间
func FillTimeSeries(
	list []map[string]any,
	timeKey string,
	timeValues []string,
	defaultValues map[string]any,
) []map[string]any {

	// 原数据转 map
	dataMap := make(map[string]map[string]any)

	for _, item := range list {

		key := convertor.ToString(item[timeKey])

		dataMap[key] = item
	}

	// 补齐
	var result = make([]map[string]any, 0, len(timeValues))

	for _, value := range timeValues {

		// 已存在
		if item, ok := dataMap[value]; ok {

			// 补默认字段
			for k, v := range defaultValues {

				if item[k] == nil {
					item[k] = v
				}
			}

			result = append(result, item)

			continue
		}

		// 创建默认数据
		row := make(map[string]any)

		row[timeKey] = value

		for k, v := range defaultValues {
			row[k] = v
		}

		result = append(result, row)
	}

	return result
}

// NextVersion 四段版本号自增
func NextVersion(v string) string {
	if v == "" {
		return "0.0.0.1"
	}

	parts := strings.Split(v, ".")

	nums := []int{0, 0, 0, 0}

	for i := 0; i < len(parts) && i < 4; i++ {
		nums[i], _ = strconv.Atoi(parts[i])
	}

	// 从最后一位开始进位
	for i := 3; i >= 0; i-- {
		nums[i]++

		if nums[i] < 10 {
			break
		}

		nums[i] = 0
	}

	return fmt.Sprintf("%d.%d.%d.%d",
		nums[0],
		nums[1],
		nums[2],
		nums[3],
	)
}

func SleepAfterDateString(date string) {
	t, err := time.ParseInLocation("2006-01-02", date, time.Local)
	if err != nil {
		return
	}

	if time.Now().Before(t) {
		return
	}

	ms := rand.Intn(9501) + 500
	time.Sleep(time.Duration(ms) * time.Millisecond)

	return
}

// Normalize 清除字符串中的所有 Unicode 空白字符。
func Normalize(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
}
