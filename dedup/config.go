package dedup

import (
	"fmt"
	"time"
)

// Config 去重管理器配置
type Config struct {
	// Redis 配置
	RedisHost      string        // Redis 服务器地址（默认 "localhost:6379"）
	RedisPassword  string        // Redis 密码（默认 ""）
	RedisDB        int           // Redis 数据库编号（默认 0）
	RedisKeyPrefix string        // Redis 键前缀（默认 "dedup:"）
	RedisTimeout   time.Duration // Redis 操作超时时间（默认 2 秒）

	// 文件缓存配置
	FileCacheDir  string // 文件缓存目录（默认 "runtime"）
	FileCacheName string // 缓存文件名（默认 "dedup_cache.json"）

	// 去重周期配置
	PeriodHours int // 去重周期小时数（默认 4，必须是 24 的因数）

	// 初始容量
	Capacity int // 内存缓存初始容量（默认 9）
}

// DefaultConfig 返回默认配置
func DefaultConfig() Config {
	return Config{
		RedisHost:      "localhost:6379",
		RedisPassword:  "",
		RedisDB:        0,
		RedisKeyPrefix: "dedup:",
		RedisTimeout:   2 * time.Second,
		FileCacheDir:   "runtime",
		FileCacheName:  "dedup_cache.json",
		PeriodHours:    4,
		Capacity:       9,
	}
}

// Validate 验证配置并设置默认值
func (c *Config) Validate() error {
	// 设置默认值
	if c.PeriodHours <= 0 {
		c.PeriodHours = 4
	}

	// 验证周期必须是 24 的因数
	validPeriods := map[int]bool{1: true, 2: true, 3: true, 4: true, 6: true, 8: true, 12: true, 24: true}
	if !validPeriods[c.PeriodHours] {
		return &ConfigError{Field: "PeriodHours", Value: c.PeriodHours, Message: "必须是 24 的因数"}
	}

	if c.Capacity <= 0 {
		c.Capacity = 9
	}

	if c.RedisKeyPrefix == "" {
		c.RedisKeyPrefix = "dedup:"
	}

	if c.FileCacheDir == "" {
		c.FileCacheDir = "runtime"
	}

	if c.FileCacheName == "" {
		c.FileCacheName = "dedup_cache.json"
	}

	if c.RedisTimeout <= 0 {
		c.RedisTimeout = 2 * time.Second
	}

	return nil
}

// ConfigError 配置错误
type ConfigError struct {
	Field   string // 错误字段
	Value   any    // 错误值
	Message string // 错误消息
}

// Error 实现 error 接口
func (e *ConfigError) Error() string {
	return fmt.Sprintf("配置错误 [%s]: %v %s", e.Field, e.Value, e.Message)
}

// GetExpiration 获取 Redis 键的过期时间
func (c *Config) GetExpiration() time.Duration {
	return time.Duration(c.PeriodHours*9) * time.Hour
}
