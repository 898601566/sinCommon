package dedup

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/898601566/sinCommon/async"
)

// DedupManager 周期性去重管理器
// 管理内容去重逻辑，确保每个周期相同内容只处理一次

// ==================== Redis 相关类型声明 ====================

// RedisClient Redis 客户端接口
type RedisClient interface {
	Ping(ctx context.Context) *RedisStatusCmd
	Get(ctx context.Context, key string) *RedisStringCmd
	Set(ctx context.Context, key string, value any, expiration time.Duration) *RedisStatusCmd
	Del(ctx context.Context, keys ...string) *RedisIntCmd
}

// RedisStatusCmd Redis 状态命令结果
type RedisStatusCmd struct {
	val string
	err error
}

// NewRedisStatusCmd 创建 Redis 状态命令结果
func NewRedisStatusCmd(val string, err error) *RedisStatusCmd {
	return &RedisStatusCmd{val: val, err: err}
}

// Err 返回错误
func (c *RedisStatusCmd) Err() error {
	return c.err
}

// RedisStringCmd Redis 字符串命令结果
type RedisStringCmd struct {
	val string
	err error
}

// NewRedisStringCmd 创建 Redis 字符串命令结果
func NewRedisStringCmd(val string, err error) *RedisStringCmd {
	return &RedisStringCmd{val: val, err: err}
}

// Err 返回错误
func (c *RedisStringCmd) Err() error {
	return c.err
}

// Result 返回结果
func (c *RedisStringCmd) Result() (string, error) {
	return c.val, c.err
}

// RedisIntCmd Redis 整数命令结果
type RedisIntCmd struct {
	val int64
	err error
}

// NewRedisIntCmd 创建 Redis 整数命令结果
func NewRedisIntCmd(val int64, err error) *RedisIntCmd {
	return &RedisIntCmd{val: val, err: err}
}

// Err 返回错误
func (c *RedisIntCmd) Err() error {
	return c.err
}

// DedupManager 去重管理器
// 按可配置周期（PeriodHours，须为 24 的因数）对内容判重，同一周期内重复内容只处理一次
// 存储策略为三级回退：Redis（跨进程共享）-> 文件缓存（进程重启恢复）-> 纯内存；
// 所有公共方法并发安全
type DedupManager struct {
	// 配置
	config Config

	// 内存缓存
	diary map[string]map[string]bool // 周期key -> 内容 -> 是否已处理
	mutex sync.RWMutex               // 读写锁（并发安全）

	// Redis 相关
	redisMode   bool // 是否使用 Redis
	redisMutex  sync.RWMutex
	redisCtx    context.Context
	redisClient RedisClient

	// 文件缓存
	fileWriteMutex sync.Mutex

	// 异步任务管理
	asyncMgr *async.AsyncManager

	// 清理追踪
	lastCleanupPeriod string
}

// NewDedupManager 创建去重管理器
func NewDedupManager(config Config) (*DedupManager, error) {
	// 验证并设置默认值
	if err := config.Validate(); err != nil {
		return nil, err
	}

	dm := &DedupManager{
		config:            config,
		diary:             make(map[string]map[string]bool, config.Capacity),
		redisCtx:          context.Background(),
		asyncMgr:          async.GetGlobalAsyncManager(),
		lastCleanupPeriod: calculatePeriodKey(time.Now(), config.PeriodHours),
	}

	// 尝试初始化 Redis
	if err := dm.initRedis(); err != nil {
		// Redis 初始化失败是可接受的，降级到文件缓存
		fmt.Printf("Redis 不可用，使用文件缓存: %v\n", err)
	}

	// 根据存储模式加载缓存
	if dm.redisMode {
		dm.loadCurrentPeriodFromRedis()
	} else {
		dm.loadFromFileCache()
	}

	return dm, nil
}

// initRedis 初始化 Redis 连接
func (dm *DedupManager) initRedis() error {
	// 检查是否提供了 Redis 客户端创建函数
	// 这里需要调用方通过 SetRedisClient 设置客户端
	// 默认情况下不启用 Redis
	return fmt.Errorf("Redis 客户端未设置")
}

// SetRedisClient 设置 Redis 客户端
func (dm *DedupManager) SetRedisClient(client RedisClient) error {
	ctx, cancel := context.WithTimeout(dm.redisCtx, dm.config.RedisTimeout)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return err
	}

	dm.redisClient = client
	dm.redisMode = true
	fmt.Printf("✓ Redis 去重缓存已启用\n")
	return nil
}

// loadCurrentPeriodFromRedis 从 Redis 加载当前周期的数据
func (dm *DedupManager) loadCurrentPeriodFromRedis() {
	periodKey := dm.calculatePeriodKey()

	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	if dm.diary[periodKey] == nil {
		dm.diary[periodKey] = make(map[string]bool, dm.config.Capacity)
	}

	fmt.Printf("Redis 去重模式已启用（内存缓存为空，采用懒加载模式）\n")
}

// IsContentOnce 检查当前周期内容是否已经处理过
func (dm *DedupManager) IsContentOnce(content string) bool {
	// 内容过滤：删除开头的 "," 和末尾的 "\n"
	content = strings.TrimPrefix(content, ",")
	content = strings.TrimSuffix(content, "\n")

	currentPeriodKey := dm.calculatePeriodKey()

	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	// 检查是否需要清理历史数据
	if dm.lastCleanupPeriod != currentPeriodKey {
		dm.cleanupAllExcept(currentPeriodKey)
		dm.lastCleanupPeriod = currentPeriodKey
	}

	// 根据存储模式处理
	if dm.redisMode {
		return dm.isContentOnceRedis(currentPeriodKey, content)
	}
	return dm.isContentOnceMemory(currentPeriodKey, content)
}

// isContentOnceRedis Redis 模式的内容检查
func (dm *DedupManager) isContentOnceRedis(periodKey, content string) bool {
	// 初始化内存缓存
	if dm.diary[periodKey] == nil {
		dm.diary[periodKey] = make(map[string]bool, dm.config.Capacity)
	}

	// 优先检查内存缓存
	if dm.diary[periodKey][content] {
		return false
	}

	// 内存缓存未命中，查询 Redis
	if dm.redisClient != nil {
		redisKey := dm.config.RedisKeyPrefix + periodKey + ":" + content
		ctx, cancel := context.WithTimeout(dm.redisCtx, dm.config.RedisTimeout)
		defer cancel()

		result := dm.redisClient.Get(ctx, redisKey)
		if result.Err() == nil && result.val != "" {
			dm.diary[periodKey][content] = true
			return false
		}
	}

	// 未处理过，标记为已处理
	dm.diary[periodKey][content] = true

	// ⭐ v3.1 修复：统一使用 AsyncManager 管理 goroutine
	dm.asyncMgr.Go(func() {
		dm.syncToRedisAsync(periodKey, content)
	})

	return true
}

// isContentOnceMemory 内存模式的内容检查
func (dm *DedupManager) isContentOnceMemory(periodKey, content string) bool {
	if dm.diary[periodKey] == nil {
		dm.diary[periodKey] = make(map[string]bool, dm.config.Capacity)
	}

	if dm.diary[periodKey][content] {
		return false
	}

	dm.diary[periodKey][content] = true

	// ⭐ v3.1 修复：统一使用 AsyncManager 管理 goroutine
	dm.asyncMgr.Go(func() {
		dm.saveToFileCacheAsync()
	})

	return true
}

// syncToRedisAsync 异步同步到 Redis
func (dm *DedupManager) syncToRedisAsync(periodKey, content string) {
	dm.redisMutex.Lock()
	defer dm.redisMutex.Unlock()

	if dm.redisClient == nil {
		return
	}

	ctx, cancel := context.WithTimeout(dm.redisCtx, dm.config.RedisTimeout)
	defer cancel()

	redisKey := dm.config.RedisKeyPrefix + periodKey + ":" + content
	dm.redisClient.Set(ctx, redisKey, "1", dm.config.GetExpiration())
}

// cleanupAllExcept 清理除指定周期外的所有记录
func (dm *DedupManager) cleanupAllExcept(keepPeriod string) {
	// 清理内存
	for period := range dm.diary {
		if period != keepPeriod {
			delete(dm.diary, period)
		}
	}

	// ⭐ v3.1 修复：统一使用 AsyncManager 管理 goroutine
	// 清理 Redis（异步）
	if dm.redisMode {
		dm.asyncMgr.Go(func() {
			dm.cleanupAllRedisExcept(keepPeriod)
		})
	}
}

// cleanupAllRedisExcept 清理 Redis 中除指定周期外的所有数据
func (dm *DedupManager) cleanupAllRedisExcept(keepPeriod string) {
	if dm.redisClient == nil {
		return
	}

	dm.redisMutex.Lock()
	defer dm.redisMutex.Unlock()

	ctx, cancel := context.WithTimeout(dm.redisCtx, dm.config.RedisTimeout)
	defer cancel()

	for period := range dm.diary {
		if period != keepPeriod {
			pattern := dm.config.RedisKeyPrefix + period + ":*"
			dm.redisClient.Del(ctx, pattern)
		}
	}
}

// ==================== 文件缓存相关 ====================

// maxFileCachePeriods 文件缓存最多保存的周期数（4小时周期 x 18 = 3天）
const maxFileCachePeriods = 18

// fileCacheData 文件缓存数据结构
type fileCacheData struct {
	Version int                        `json:"version"`
	Data    map[string]map[string]bool `json:"data"`
}

// getRecentPeriods 获取最近的N个周期（用于限制文件缓存大小）
func (dm *DedupManager) getRecentPeriods() map[string]bool {
	recentPeriods := make(map[string]bool, maxFileCachePeriods)
	now := time.Now()

	// 生成最近 N 个周期的 key
	for i := 0; i < maxFileCachePeriods; i++ {
		periodTime := now.Add(-time.Duration(i*dm.config.PeriodHours) * time.Hour)
		periodKey := calculatePeriodKeyAt(periodTime, dm.config.PeriodHours)
		recentPeriods[periodKey] = true
	}

	return recentPeriods
}

// loadFromFileCache 从文件加载缓存
func (dm *DedupManager) loadFromFileCache() {
	os.MkdirAll(dm.config.FileCacheDir, 0755)

	cachePath := dm.getCacheFilePath()
	data, err := os.ReadFile(cachePath)
	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Printf("读取去重缓存文件失败: %v\n", err)
		}
		dm.diary = make(map[string]map[string]bool, dm.config.Capacity)
		return
	}

	var cache fileCacheData
	if err := json.Unmarshal(data, &cache); err != nil {
		fmt.Printf("解析去重缓存文件失败: %v\n", err)
		dm.diary = make(map[string]map[string]bool, dm.config.Capacity)
		return
	}

	dm.diary = cache.Data
	fmt.Printf("✓ 已从文件加载去重缓存 (%d 条记录)\n", dm.countTotalEntries())
}

// saveToFileCacheAsync 异步保存缓存到文件
func (dm *DedupManager) saveToFileCacheAsync() {
	dm.mutex.RLock()

	// ⭐ v3.1 新增：获取最近N个周期，用于过滤
	recentPeriods := dm.getRecentPeriods()

	dataToSave := make(map[string]map[string]bool)
	for k, v := range dm.diary {
		// ⭐ v3.1 新增：仅保存最近的周期
		if !recentPeriods[k] {
			continue // 跳过过期的周期
		}
		innerMap := make(map[string]bool, len(v))
		for innerK, innerV := range v {
			innerMap[innerK] = innerV
		}
		dataToSave[k] = innerMap
	}
	dm.mutex.RUnlock()

	cache := fileCacheData{
		Version: 1,
		Data:    dataToSave,
	}

	jsonData, err := json.MarshalIndent(cache, "", "  ")
	if err != nil {
		fmt.Printf("序列化去重缓存失败: %v\n", err)
		return
	}

	dm.fileWriteMutex.Lock()
	defer dm.fileWriteMutex.Unlock()

	cachePath := dm.getCacheFilePath()
	tempPath := cachePath + ".tmp"
	if err := os.WriteFile(tempPath, jsonData, 0644); err != nil {
		fmt.Printf("写入去重缓存文件失败: %v\n", err)
		return
	}

	if err := os.Rename(tempPath, cachePath); err != nil {
		fmt.Printf("重命名去重缓存文件失败: %v\n", err)
	}
}

// getCacheFilePath 获取缓存文件路径
func (dm *DedupManager) getCacheFilePath() string {
	return filepath.Join(dm.config.FileCacheDir, dm.config.FileCacheName)
}

// countTotalEntries 统计总记录数
func (dm *DedupManager) countTotalEntries() int {
	total := 0
	for _, m := range dm.diary {
		total += len(m)
	}
	return total
}

// ==================== 公共方法 ====================

// HasContent 检查指定周期的内容是否已处理（只读操作）
func (dm *DedupManager) HasContent(period string, content string) bool {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()

	if dm.diary[period] == nil {
		return false
	}
	return dm.diary[period][content]
}

// GetPeriodContentCount 获取指定周期已处理的内容数量
func (dm *DedupManager) GetPeriodContentCount(period string) int {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()

	if dm.diary[period] == nil {
		return 0
	}
	return len(dm.diary[period])
}

// GetCurrentPeriodContentCount 获取当前周期已处理的内容数量
func (dm *DedupManager) GetCurrentPeriodContentCount() int {
	return dm.GetPeriodContentCount(dm.calculatePeriodKey())
}

// ClearPeriod 清空指定周期的所有记录
func (dm *DedupManager) ClearPeriod(period string) {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	delete(dm.diary, period)

	// ⭐ v3.1 修复：统一使用 AsyncManager 管理 goroutine
	if !dm.redisMode {
		dm.asyncMgr.Go(func() {
			dm.saveToFileCacheAsync()
		})
	}
}

// Reset 重置所有去重记录
func (dm *DedupManager) Reset() {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	dm.diary = make(map[string]map[string]bool, dm.config.Capacity)

	os.Remove(dm.getCacheFilePath())
}

// Cleanup 清理过期的记录
func (dm *DedupManager) Cleanup(periodsBefore int) {
	dm.mutex.Lock()
	defer dm.mutex.Unlock()

	if periodsBefore <= 0 {
		dm.diary = make(map[string]map[string]bool, dm.config.Capacity)
		os.Remove(dm.getCacheFilePath())
		return
	}

	// 计算要保留的周期
	now := time.Now()
	keepPeriods := make(map[string]bool)
	for i := 0; i < periodsBefore; i++ {
		periodTime := now.Add(-time.Duration(i*dm.config.PeriodHours) * time.Hour)
		keepPeriods[calculatePeriodKeyAt(periodTime, dm.config.PeriodHours)] = true
	}

	// 删除不在保留列表中的周期
	for period := range dm.diary {
		if !keepPeriods[period] {
			delete(dm.diary, period)
		}
	}

	// ⭐ v3.1 修复：统一使用 AsyncManager 管理 goroutine
	if !dm.redisMode {
		dm.asyncMgr.Go(func() {
			dm.saveToFileCacheAsync()
		})
	}
}

// GetStats 获取统计信息
func (dm *DedupManager) GetStats() map[string]any {
	dm.mutex.RLock()
	defer dm.mutex.RUnlock()

	stats := make(map[string]any)
	currentPeriod := dm.calculatePeriodKey()

	if dm.diary[currentPeriod] != nil {
		stats["current_period_count"] = len(dm.diary[currentPeriod])
	} else {
		stats["current_period_count"] = 0
	}

	stats["total_periods"] = len(dm.diary)

	totalEntries := 0
	for _, periodMap := range dm.diary {
		totalEntries += len(periodMap)
	}
	stats["total_entries"] = totalEntries

	if dm.redisMode {
		stats["storage_mode"] = "redis"
	} else {
		stats["storage_mode"] = "file"
	}

	stats["period_hours"] = dm.config.PeriodHours
	stats["current_period"] = currentPeriod

	return stats
}

// ==================== 周期计算 ====================

// CalculateCurrentPeriodKey 计算当前周期的 key（导出方法）
func (dm *DedupManager) CalculateCurrentPeriodKey() string {
	return calculatePeriodKey(time.Now(), dm.config.PeriodHours)
}

// calculatePeriodKey 计算当前周期的 key（内部方法）
func (dm *DedupManager) calculatePeriodKey() string {
	return calculatePeriodKey(time.Now(), dm.config.PeriodHours)
}

// calculatePeriodKeyAt 计算指定时间的周期 key
func calculatePeriodKeyAt(t time.Time, periodHours int) string {
	hour := t.Hour()
	periodHour := (hour / periodHours) * periodHours
	return fmt.Sprintf("%04d-%02d-%02d-%02d", t.Year(), t.Month(), t.Day(), periodHour)
}

// calculatePeriodKey 计算周期的 key
func calculatePeriodKey(t time.Time, periodHours int) string {
	return calculatePeriodKeyAt(t, periodHours)
}

// CalculatePeriodKey 计算周期 key（导出函数）
func CalculatePeriodKey(t time.Time, periodHours int) string {
	return calculatePeriodKeyAt(t, periodHours)
}
