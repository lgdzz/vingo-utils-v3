package router

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lgdzz/vingo-utils-v3/logs"
	"github.com/lgdzz/vingo-utils-v3/redis"
	"github.com/lgdzz/vingo-utils-v3/vingo"
)

// BaseMiddle 基础中间件，负责方法校验和基础上下文注入
func BaseMiddle(hook *Hook) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method

		if _, ok := hook.AllowMethods[method]; ok {
			c.Set("requestStart", time.Now())
			c.Set("requestUUID", vingo.GetUUID())
			if hook.BaseMiddle != nil {
				hook.BaseMiddle(c)
			}
		} else {
			// 禁止的方法
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "Forbidden method: " + method,
			})
		}
	}
}

// skipRequestLog 判断是否跳过请求访问日志（如打包的前端静态资源）
func skipRequestLog(c *gin.Context) bool {
	return c.GetBool("skipRequestLog")
}

// requestLogMiddleware 请求日志中间件，放在异常处理外层以记录最终响应
func requestLogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			// 仅记录经过 BaseMiddle 且允许方法的非静态请求，保持原有业务日志范围
			if _, ok := c.Get("requestStart"); ok && !skipRequestLog(c) {
				requestLog(c)
			}
		}()
		c.Next()
	}
}

func requestLog(c *gin.Context) {
	logs.Request(
		"请求访问",
		vingo.JsonToStringRaw(map[string]any{
			"requestUUID":     c.GetString("requestUUID"),
			"method":          c.Request.Method,
			"path":            c.Request.URL.Path,
			"query":           c.Request.URL.RawQuery,
			"status":          c.Writer.Status(),
			"cost":            time.Since(c.GetTime("requestStart")).String(),
			"clientIP":        c.ClientIP(),
			"requestBody":     c.GetString("requestBody"),
			"responseMessage": c.GetString("responseMessage"),
			"user":            c.GetString("user"),
		}),
	)
}

const (
	idempotentKeyPrefix    = "router:idempotency:" // Redis key 前缀
	idempotentExpiration   = 60 * time.Minute      // 幂等键保留时间
	idempotentMaxBodySize  = 1 << 20               // 请求体超过 1MB 时不启用幂等处理
	idempotentMaxKeyLength = 128                   // 幂等键超过此长度后使用摘要缩短
)

// Idempotent 默认幂等处理：写方法携带 __token__ 时，60 分钟内只处理一次。
// 未携带幂等键时不处理；业务失败或 panic 时释放占位，允许同 key 重试；Redis 未配置或异常时放行。
func Idempotent(redisApi *redis.Api) gin.HandlerFunc {
	return func(c *gin.Context) {
		if redisApi == nil || redisApi.Client == nil || !idempotentMethod(c.Request.Method) {
			c.Next()
			return
		}

		uniqueKey, ok := readIdempotentKey(c)
		if !ok || uniqueKey == "" {
			c.Next()
			return
		}
		uniqueKey = normalizeIdempotentKey(uniqueKey)

		identity := fmt.Sprintf("ip:%s", c.ClientIP())
		if userId := c.GetInt("userId"); userId > 0 {
			identity = fmt.Sprintf("user:%d", userId)
		}
		redisKey := redisApi.Config.Prefix + fmt.Sprintf(
			"%s%s:%s:%s:%s",
			idempotentKeyPrefix, identity, c.Request.Method, c.Request.URL.Path, uniqueKey,
		)

		// 原子占位，避免并发请求同时进入业务处理
		claimed, err := redisApi.Client.SetNX(redisKey, "1", idempotentExpiration).Result()
		if err != nil {
			// Redis 异常时放行，保持原有降级逻辑
			logs.Debug(fmt.Sprintf("幂等Redis异常，已放行：%v", err))
			c.Next()
			return
		}

		if !claimed {
			(&vingo.Context{Context: c}).Response(&vingo.ResponseData{
				Message: "重复请求，请勿重复提交",
				Error:   1,
			})
			c.Abort()
			return
		}

		// 业务 panic 时释放占位，允许同 key 重试
		defer func() {
			if r := recover(); r != nil {
				releaseIdempotentKey(redisApi, redisKey)
				panic(r)
			}
		}()

		c.Next()

		// responseError 由 vingo.Context.Response 写入；HTTP 状态码兜底直接 c.JSON 的错误响应
		if idempotentResponseFailed(c) {
			releaseIdempotentKey(redisApi, redisKey)
		}
	}
}

// readIdempotentKey 读取请求体中的幂等键，并完整恢复请求体供后续绑定使用
func readIdempotentKey(c *gin.Context) (string, bool) {
	if c.Request.Body == nil || c.Request.ContentLength == 0 {
		return "", false
	}
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, idempotentMaxBodySize+1))
	if err != nil {
		restoreIdempotentBody(c, body, true)
		return "", false
	}
	if len(body) > idempotentMaxBodySize {
		restoreIdempotentBody(c, body, true)
		return "", false
	}
	restoreIdempotentBody(c, body, false)
	var input struct {
		IdempotencyKey string `json:"__token__"`
	}
	if err := json.Unmarshal(body, &input); err != nil {
		return "", false
	}
	return strings.TrimSpace(input.IdempotencyKey), true
}

// restoreIdempotentBody 恢复请求体；hasRemaining 表示原始请求体还有未读取内容
func restoreIdempotentBody(c *gin.Context, body []byte, hasRemaining bool) {
	reader := io.Reader(bytes.NewReader(body))
	if hasRemaining && c.Request.Body != nil {
		reader = io.MultiReader(reader, c.Request.Body)
	}
	c.Request.Body = io.NopCloser(reader)
}

// normalizeIdempotentKey 缩短超长幂等键，保持同一原键映射到同一 Redis key
func normalizeIdempotentKey(key string) string {
	if len(key) <= idempotentMaxKeyLength {
		return key
	}
	return fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(key)))
}

// releaseIdempotentKey 释放幂等占位，失败时记录日志
func releaseIdempotentKey(redisApi *redis.Api, key string) {
	if redisApi == nil || redisApi.Client == nil {
		return
	}
	if err := redisApi.Client.Del(key).Err(); err != nil {
		logs.Warn(fmt.Sprintf("释放幂等键失败：%v", err))
	}
}

// idempotentResponseFailed 判断业务响应是否失败，用于决定是否释放幂等占位
func idempotentResponseFailed(c *gin.Context) bool {
	return c.GetInt("responseError") != 0 || c.Writer.Status() >= http.StatusBadRequest
}

// idempotentMethod 仅对写方法启用幂等处理
func idempotentMethod(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}
