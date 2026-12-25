// *****************************************************************************
// 作者: lgdz
// 创建时间: 2025/6/26
// 描述：
// *****************************************************************************

package ctype

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/duke-git/lancet/v2/random"
	"github.com/lgdzz/vingo-utils-v3/cryptor"
	"github.com/lgdzz/vingo-utils-v3/moment"
	"github.com/lgdzz/vingo-utils-v3/vingo"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const (
	MinPasswordLen = 6  // 最小密码长度
	MaxPasswordLen = 25 // 最大密码长度

	PasswordWeak   = 1 // 简单密码
	PasswordMedium = 2 // 中等密码，任意两种字符组合
	PasswordStrong = 3 // 复杂密码，必须包含四种字符组合

	passwordCollideMax     = 3   // 最大碰撞次数
	passwordCollideLockSec = 600 // 碰撞锁定秒数（10分钟）
)

type Password Ciphertext

type PasswordObj struct {
	PasswordLevel   int               `json:"passwordLevel"`
	PasswordMd5     string            `json:"passwordMd5"`
	Salt            string            `json:"salt"`
	CreatedAt       *moment.LocalTime `json:"createdAt,omitempty"`
	IsTemp          bool              `json:"isTemp,omitempty"`
	TotpLogin       bool              `json:"totpLogin,omitempty"` // 登录是否二次验证
	TotpSecret      string            `json:"totpSecret,omitempty"`
	TotpUrl         string            `json:"totpUrl,omitempty"`
	TotpIssuer      string            `json:"totpIssuer,omitempty"`
	TotpAccountName string            `json:"totpAccountName,omitempty"`

	CollideNum         int               `json:"collideNum,omitempty"`         // 碰撞次数
	CollideReleaseTime *moment.LocalTime `json:"collideReleaseTime,omitempty"` // 碰撞释放时间
}

type PasswordPublicObj struct {
	PasswordLevel   int               `json:"passwordLevel"`
	CreatedAt       *moment.LocalTime `json:"createdAt,omitempty"`
	IsTemp          bool              `json:"isTemp,omitempty"`
	TotpLogin       bool              `json:"totpLogin,omitempty"` // 登录是否二次验证
	TotpIssuer      string            `json:"totpIssuer,omitempty"`
	TotpAccountName string            `json:"totpAccountName,omitempty"`
}

// ========== GORM 接口 ==========

func (s Password) Value() (driver.Value, error) {
	return Ciphertext(s).Value()
}

func (s *Password) Scan(value any) error {
	return (*Ciphertext)(s).Scan(value)
}

func (s Password) String() string {
	return string(s)
}

// NewPassword 生成密码（加密 + salt + 时间）
func NewPassword(raw string, level int, isTemp bool) Password {
	checkPasswordLevel(raw, level)
	salt := random.RandString(6)
	md5 := cryptor.Md5(cryptor.Md5(raw) + salt)
	obj := &PasswordObj{
		PasswordLevel: level,
		PasswordMd5:   md5,
		Salt:          salt,
		CreatedAt:     moment.NowLocalTime(),
		IsTemp:        isTemp,
	}
	return mustMarshalPassword(obj)
}

// ReplacePassword 替换密码
func (s *Password) ReplacePassword(raw string, level int, isTemp bool) Password {
	checkPasswordLevel(raw, level)
	o := s.getObj()
	o.Salt = random.RandString(6)
	o.PasswordMd5 = cryptor.Md5(cryptor.Md5(raw) + o.Salt)
	o.PasswordLevel = level
	o.CreatedAt = moment.NowLocalTime()
	o.IsTemp = isTemp
	return mustMarshalPassword(o)
}

// checkPasswordLevel 密码强度检查
func checkPasswordLevel(raw string, level int) {
	n := len(raw)

	if n < MinPasswordLen || n > MaxPasswordLen {
		panic(fmt.Sprintf("密码长度需符合 %d-%d 个字符长度要求", MinPasswordLen, MaxPasswordLen))
	}

	hasDigit, hasUpper, hasLower, hasSpecial := analyzeChars(raw)

	switch level {
	case PasswordMedium:
		if countTrue(hasDigit, hasUpper, hasLower, hasSpecial) < 2 {
			panic("密码需满足至少两种字符组合（数字、大写字母、小写字母、特殊符号）")
		}
	case PasswordStrong:
		if !(hasDigit && hasUpper && hasLower && hasSpecial) {
			panic("密码需满足四种字符组合（数字、大写字母、小写字母、特殊符号）")
		}
	}
}

// EnableTotp 启用totp
func (s *Password) EnableTotp(issuer string, accountName string) {
	obj := s.getObj()
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: accountName,
		Period:      30,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		panic(err)
	}
	obj.TotpSecret = key.Secret()
	obj.TotpUrl = key.URL()
	obj.TotpIssuer = issuer
	obj.TotpAccountName = accountName
	*s = mustMarshalPassword(obj)
}

// DisableTotp 禁用totp
func (s *Password) DisableTotp() {
	o := s.getObj()
	o.TotpLogin = false
	o.TotpSecret = ""
	o.TotpUrl = ""
	*s = mustMarshalPassword(o)
}

// GetTotpUrl 获取totp绑定地址
func (s Password) GetTotpUrl() string {
	o := s.getObj()
	return o.TotpUrl
}

// MatchTotp totp验证。force 为 true 时要求已初始化 totp，否则 panic；为 false 时未开启直接通过。
func (s *Password) MatchTotp(code string, force bool, update func(password Password), skew ...uint) bool {
	o := s.getObj()
	if o.TotpSecret == "" {
		if !force {
			// 未开启直接过
			return true
		}
		panic("未初始化totp，无法进行强制验证")
	}

	if o.CollideReleaseTime != nil && o.CollideReleaseTime.GtNow() {
		panic("尝试多次验证失败，触发防碰撞安全机制，请稍后再试~")
	}

	var skew_ uint = 1
	if len(skew) > 0 {
		skew_ = skew[0]
	}
	valid, err := totp.ValidateCustom(code, o.TotpSecret, time.Now(), totp.ValidateOpts{
		Period:    30,
		Skew:      skew_, // 允许前后N个周期，默认1个
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
	})
	if err != nil {
		valid = false
	}

	if !valid {
		o.CollideNum++
		if o.CollideNum >= 3 {
			// 超过3次更新锁定时间（1分钟）
			o.CollideReleaseTime = vingo.Of(moment.NowLocalTime().Add(60))
		}
	} else {
		o.CollideNum = 0
		o.CollideReleaseTime = nil
	}

	*s = mustMarshalPassword(o)

	// 更新password字段，具体逻辑外部实现
	update(*s)

	return valid
}

// GenerateTotpCode 生成totp验证码
func (s Password) GenerateTotpCode() string {
	o := s.getObj()
	code, err := totp.GenerateCode(o.TotpSecret, time.Now())
	if err != nil {
		panic(err)
	}
	return code
}

func (s Password) GetTotpLogin() bool {
	o := s.getObj()
	return o.TotpLogin
}

func (s *Password) SetTotpLogin(val bool) {
	o := s.getObj()
	o.TotpLogin = val
	*s = mustMarshalPassword(o)
}

// CreatedAt 获取密码创建时间
func (s Password) CreatedAt() *moment.LocalTime {
	o := s.getObj()
	return o.CreatedAt
}

// Match 判断密码是否等于指定原始密码。
// 传入 update 回调时启用防碰撞验证：连续错误 3 次锁定 10 分钟，状态变化由回调交外部落库；
// 未传或传入 nil 时仅做纯比对，不读取也不改变碰撞状态。
func (s Password) Match(raw string, update ...func(password Password)) bool {
	o := s.getObj()

	// 未启用防碰撞：保持原有纯比对行为
	if len(update) == 0 || update[0] == nil {
		return o.PasswordMd5 == cryptor.Md5(cryptor.Md5(raw)+o.Salt)
	}

	// 锁定期内直接拒绝验证
	if o.CollideReleaseTime != nil && o.CollideReleaseTime.GtNow() {
		panic("密码尝试多次错误，触发防碰撞安全机制，已锁定10分钟，请稍后再试~")
	}

	// 锁定已到期则清零计数，避免一次输错再次触锁
	if o.CollideReleaseTime != nil {
		o.CollideNum = 0
		o.CollideReleaseTime = nil
	}

	matched := o.PasswordMd5 == cryptor.Md5(cryptor.Md5(raw)+o.Salt)
	if matched {
		o.CollideNum = 0
		o.CollideReleaseTime = nil
	} else {
		o.CollideNum++
		if o.CollideNum >= passwordCollideMax {
			o.CollideReleaseTime = vingo.Of(moment.NowLocalTime().Add(passwordCollideLockSec))
		}
	}

	update[0](mustMarshalPassword(o))
	return matched
}

// IsExpired 检查是否过期
func (s Password) IsExpired(day int) bool {
	o := s.getObj()
	if o.CreatedAt == nil && !o.IsTemp {
		return false
	}
	// 临时密码 或 超过有效期
	return o.IsTemp || time.Since(o.CreatedAt.Time()) > time.Duration(day)*24*time.Hour
}

func mustMarshalPassword(obj *PasswordObj) Password {
	bs, err := json.Marshal(obj)
	if err != nil {
		panic(fmt.Sprintf("密码序列化失败: %v", err))
	}
	return Password(bs)
}

func (s Password) getObj() *PasswordObj {
	str := strings.TrimSpace(string(s))
	if str == "" {
		return &PasswordObj{}
	}
	var obj PasswordObj
	if err := json.Unmarshal([]byte(str), &obj); err != nil {
		panic(fmt.Sprintf("密码格式错误，无法解析: %v", err))
	}
	return &obj
}

// 工具函数：字符分析
func analyzeChars(pass string) (hasDigit, hasUpper, hasLower, hasSpecial bool) {
	for _, ch := range pass {
		switch {
		case unicode.IsDigit(ch):
			hasDigit = true
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsPunct(ch), unicode.IsSymbol(ch):
			hasSpecial = true
		}
	}
	return
}

// 工具函数：统计 true 个数
func countTrue(flags ...bool) int {
	count := 0
	for _, f := range flags {
		if f {
			count++
		}
	}
	return count
}

func (s Password) GetPasswordPublicObj() PasswordPublicObj {
	o := s.getObj()
	return PasswordPublicObj{
		PasswordLevel:   o.PasswordLevel,
		CreatedAt:       o.CreatedAt,
		IsTemp:          o.IsTemp,
		TotpLogin:       o.TotpLogin,
		TotpIssuer:      o.TotpIssuer,
		TotpAccountName: o.TotpAccountName,
	}
}
