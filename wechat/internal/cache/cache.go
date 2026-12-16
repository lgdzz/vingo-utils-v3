// Package cache 微信SDK共享Redis缓存适配器
package cache

import (
	"errors"
	"time"

	vRedis "github.com/lgdzz/vingo-utils-v3/redis"
)

// Cache 微信SDK缓存适配器
type Cache struct {
	RedisApi *vRedis.Api // redis操作对象
}

// New 创建缓存适配器
func New(redisApi *vRedis.Api) *Cache {
	return &Cache{RedisApi: redisApi}
}

// Get 获取一个值
func (s *Cache) Get(key string) interface{} {
	if s == nil || s.RedisApi == nil || s.RedisApi.Client == nil {
		return nil
	}
	result, err := s.RedisApi.Client.Get(key).Result()
	if err != nil {
		return nil
	}
	return result
}

// Set 设置一个值
func (s *Cache) Set(key string, val interface{}, timeout time.Duration) error {
	if s == nil || s.RedisApi == nil || s.RedisApi.Client == nil {
		return errors.New("微信Redis缓存未配置")
	}
	return s.RedisApi.Client.Set(key, val, timeout).Err()
}

// IsExist 判断key是否存在
func (s *Cache) IsExist(key string) bool {
	if s == nil || s.RedisApi == nil || s.RedisApi.Client == nil {
		return false
	}
	result, _ := s.RedisApi.Client.Exists(key).Result()
	return result > 0
}

// Delete 删除
func (s *Cache) Delete(key string) error {
	if s == nil || s.RedisApi == nil || s.RedisApi.Client == nil {
		return errors.New("微信Redis缓存未配置")
	}
	return s.RedisApi.Client.Del(key).Err()
}
