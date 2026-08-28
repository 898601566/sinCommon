// Package common 提供通用工具函数
// 本文件包含日志处理相关功能：
// - 基于 uber-go/zap 的高性能日志系统
// - 支持控制台和文件双输出
// - 按小时自动轮转日志文件
// - 支持多路径日志实例管理
// - 支持彩色控制台输出
// - 支持自定义日志输出回调
// - 异常恢复和完整调用栈追踪
// - 自动创建日志目录和文件
//
// 使用示例：
//
//	// 使用默认日志实例
//	common.InfoLog("这是一条信息日志")
//	common.ErrorLogf("错误: %s", err)
//
//	// 创建自定义路径的日志实例
//	logger := common.NewSinLog("myapp/module")
//	logger.InfoLog("模块日志")
package log

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/spf13/viper"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ==================== 日志配置常量 ====================
const (
	defaultLogDir  = "./runtime/" // 默认日志目录
	filePerm       = 0666         // 日志文件权限
	maxCallerLine  = 32           // 调用栈最大追踪行数
	maxLogFiles    = 48           // 最大日志文件数（保留最近 2 天，2×24=48）
	cleanupLogHour = 12           // 每 12 小时执行一次清理（0 点和 12 点）
)

// ==================== ANSI 颜色代码 ====================
// 用于控制台彩色输出
const (
	colorReset  = "\033[0m"
	colorBlue   = "\033[34m" // INFO 级别
	colorRed    = "\033[31m" // ERROR 级别
	colorYellow = "\033[33m" // WARN 级别
	colorGreen  = "\033[32m" // SUCCESS 级别
)

// ==================== 日志级别标记 ====================
const (
	levelDebug = "DEBUG"
	levelInfo  = "INFO"
	levelWarn  = "WARN"
	levelError = "ERROR"
	levelPanic = "PANIC"
	levelFatal = "FATAL"
)

// ==================== 全局变量 ====================
var (
	logDir           = ""                                          // 当前日志目录路径
	sinLog           = &SinLog{}                                   // 默认日志实例
	pathMapLog       = make(map[string]*SinLog)                    // 路径到日志实例的映射
	pathMapLogMutex  = &sync.RWMutex{}                             // 保护 pathMapLog 的读写锁
	fileMap          = make(map[int]map[string]*os.File)           // 小时到文件句柄的映射
	sugaredLoggerMap = make(map[int]map[string]*zap.SugaredLogger) // 小时到logger的映射
	mutex            = &sync.Mutex{}                               // 并发控制锁
	printfMutex      = &sync.Mutex{}                               // 保护Printf/Print的并发访问（防止死锁）
	lastCleanupDate  atomic.Value                                  // 上次清理日志的日期（原子操作存储 string）
)

// ==================== 初始化函数 ====================

// init 初始化日志配置
func init() {
	viper.SetDefault("logDir", defaultLogDir)
	dir := viper.GetString("logDir")

	// 先设置默认目录，确保 logDir 不为空
	if dir == "" {
		dir = defaultLogDir
	}

	// 尝试设置用户指定的目录
	if err := setLogDir(dir); err != nil {
		fmt.Printf("设置日志目录失败: %v，使用默认目录\n", err)
		// 回退到默认目录
		if err := setLogDir(defaultLogDir); err != nil {
			fmt.Printf("设置默认日志目录也失败: %v\n", err)
		}
	}

	// 确保 logDir 已被正确设置
	if logDir == "" {
		logDir = defaultLogDir
	}
}

// ==================== 类型定义 ====================

// AfterInfo 日志输出后的回调函数类型
// 用于在日志输出后执行自定义操作
// 典型场景：错误日志触发钉钉/邮件告警、关键日志写入监控指标
// 参数为日志的格式串与参数（与调用日志方法时传入的一致）
type AfterInfo func(format string, v ...any)

// SinLog 自定义日志结构体
// 支持按路径分类的日志输出和自定义回调
type SinLog struct {
	path         string        // 日志文件相对路径
	afterInfo    AfterInfo     // 日志输出后的回调函数
	afterInfoMu  sync.RWMutex  // 保护 afterInfo 的读写锁
}

// ==================== 构造函数和配置方法 ====================

// NewSinLog 创建新的日志实例
// path: 日志文件的相对路径（会自动添加前后斜杠）
// 如果路径已存在实例，直接返回缓存的实例
//
// 示例：
//
//	logger := NewSinLog("myapp/module")
//	// 日志文件将保存到 {logDir}/myapp/module/{date}.log
func NewSinLog(path string) *SinLog {
	// 标准化路径
	path = strings.Trim(path, "/")
	if path != "" {
		path = "/" + path + "/"
	}

	// 先使用读锁检查是否已存在（读多写少场景优化）
	pathMapLogMutex.RLock()
	if log, ok := pathMapLog[path]; ok {
		pathMapLogMutex.RUnlock()
		return log
	}
	pathMapLogMutex.RUnlock()

	// 确保 logDir 已设置
	if logDir == "" {
		logDir = defaultLogDir
	}

	// 创建日志目录
	// 确保 logDir 末尾有路径分隔符
	basePath := logDir
	if !strings.HasSuffix(basePath, "/") && !strings.HasSuffix(basePath, "\\") {
		basePath += string(os.PathSeparator)
	}

	fullPath := basePath + path
	if err := ensureDir(fullPath); err != nil {
		fmt.Printf("创建日志目录失败: %v，路径: %s，将只输出到控制台\n", err, fullPath)
		// 即使目录创建失败，也返回实例，只是不会写文件
	}

	// 创建并缓存日志实例（使用写锁保护）
	log := &SinLog{path: path}

	pathMapLogMutex.Lock()
	// 双重检查：可能在等待锁期间已被其他 goroutine 创建
	if existingLog, ok := pathMapLog[path]; ok {
		pathMapLogMutex.Unlock()
		return existingLog
	}
	pathMapLog[path] = log
	pathMapLogMutex.Unlock()

	return log
}

// SetAfterInfo 设置全局默认日志实例的 AfterInfo 回调
// after: 日志输出后执行的回调函数
func SetAfterInfo(after AfterInfo) {
	sinLog.SetAfterInfo(after)
}

// SetAfterInfo 设置当前日志实例的 AfterInfo 回调
// after: 日志输出后执行的回调函数
func (s *SinLog) SetAfterInfo(after AfterInfo) {
	s.afterInfoMu.Lock()
	defer s.afterInfoMu.Unlock()
	s.afterInfo = after
}

// SetDefaultLogDir 设置默认日志目录为 "./runtime/"
// 返回错误如果目录创建失败
func SetDefaultLogDir() error {
	return setLogDir(defaultLogDir)
}

// SetLogDir 设置日志目录
// dir: 日志文件保存目录
// 返回错误如果目录创建失败
func SetLogDir(dir string) error {
	return setLogDir(dir)
}

// ==================== 辅助函数 ====================

// setLogDir 内部设置日志目录的函数
func setLogDir(dir string) error {
	if dir == "" {
		return fmt.Errorf("日志目录不能为空")
	}

	if logDir == "" {
		fmt.Printf("设置日志默认目录: %s\n", dir)
	} else {
		fmt.Printf("设置日志目录: %s\n", dir)
	}

	logDir = dir
	return ensureDir(logDir)
}

// ensureDir 确保目录存在
func ensureDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(dir, os.ModePerm)
		}
		return err
	}

	if !info.IsDir() {
		return fmt.Errorf("路径 %s 不是目录", dir)
	}

	return nil
}

// formatTime 格式化时间为 [YYYY-MM-DD HH:MM:SS]
// t: 要格式化的时间
// 返回格式化后的时间字符串
func formatTime(t time.Time) string {
	return fmt.Sprintf("[%04d-%02d-%02d %02d:%02d:%02d]",
		t.Year(), t.Month(), t.Day(),
		t.Hour(), t.Minute(), t.Second())
}

// getShortPath 获取简短的文件路径（去除相同的父路径）
// 例如: "D:/project/Golang/sinBitCoin/analysis/main.go" -> "analysis/main.go"
// file: 完整的文件路径
// 返回简化后的路径
func getShortPath(file string) string {
	// 统一路径分隔符
	file = strings.ReplaceAll(file, "\\", "/")

	// 分割路径
	parts := strings.Split(file, "/")

	// 如果路径长度大于2，只显示最后2部分（去掉项目目录）
	if len(parts) > 2 {
		start := len(parts) - 2
		if start < 0 {
			start = 0
		}
		return strings.Join(parts[start:], "/")
	}

	return file
}

// buildLogPrefix 构建日志前缀
// file: 源文件路径
// line: 行号
// level: 日志级别
// useColor: 是否使用颜色
// 返回格式化的日志前缀字符串
// 格式: [时间] level 文件:行
func buildLogPrefix(file string, line int, level string, useColor bool) string {
	shortPath := getShortPath(file)
	timeStr := formatTime(time.Now())

	if useColor {
		color := getColorForLevel(level)
		return fmt.Sprintf("%s %s%s%s %s:%d ", timeStr, color, level, colorReset, shortPath, line)
	}

	return fmt.Sprintf("%s %s %s:%d ", timeStr, level, shortPath, line)
}

// getColorForLevel 根据日志级别获取颜色代码
// level: 日志级别字符串
// 返回对应的 ANSI 颜色代码
func getColorForLevel(level string) string {
	switch level {
	case levelDebug:
		return colorReset
	case levelInfo:
		return colorBlue
	case levelWarn:
		return colorYellow
	case levelError:
		return colorRed
	case levelPanic:
		return colorRed
	case levelFatal:
		return colorRed
	default:
		return colorReset
	}
}

// ==================== SinLog 方法 ====================

// DebugLog 输出 DEBUG 级别日志到文件和控制台
func (s *SinLog) DebugLog(v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Debug(v...)
}

// DebugLogf 输出格式化的 DEBUG 级别日志到文件和控制台
// format: 格式化字符串
// v: 格式化参数
func (s *SinLog) DebugLogf(format string, v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Debugf(format, v...)
}

// WarnLog 输出 WARN 级别日志到文件和控制台
func (s *SinLog) WarnLog(v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Warn(v...)
}

// WarnLogf 输出格式化的 WARN 级别日志到文件和控制台
// format: 格式化字符串
// v: 格式化参数
func (s *SinLog) WarnLogf(format string, v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Warnf(format, v...)
}

// Print 输出信息到控制台（包含时间、文件和行号，带蓝色的 INFO 标记）
func (s *SinLog) Print(v ...any) {
	printfMutex.Lock()
	defer printfMutex.Unlock()

	// skip=2 跳过两层: 1.getCallerPrefix 2.sinLog.Print
	prefix := getCallerPrefix(2, levelInfo, true)
	fmt.Print(prefix)
	fmt.Print(v...)
	fmt.Println()
}

// Printf 格式化输出信息到控制台（包含时间、文件和行号，带蓝色的 INFO 标记）
func (s *SinLog) Printf(format string, v ...any) {
	printfMutex.Lock()
	defer printfMutex.Unlock()

	// skip=2 跳过两层: 1.getCallerPrefix 2.sinLog.Printf
	prefix := getCallerPrefix(2, levelInfo, true)
	fmt.Print(prefix)
	fmt.Printf(format, v...)
	fmt.Println()
}

// getCallerPrefix 获取调用者的日志前缀
// skip: 调用栈跳过层数
// level: 日志级别
// useColor: 是否使用颜色
// 返回格式化的日志前缀
func getCallerPrefix(skip int, level string, useColor bool) string {
	_, file, line, ok := runtime.Caller(skip + 1)
	if !ok {
		return ""
	}
	return buildLogPrefix(file, line, level, useColor)
}

// InfoLog 输出 INFO 级别日志到文件和控制台
// 使用 zap.SugaredLogger 进行高性能日志输出
func (s *SinLog) InfoLog(v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Info(v...)

	// 使用读锁安全访问回调函数
	s.afterInfoMu.RLock()
	after := s.afterInfo
	s.afterInfoMu.RUnlock()

	if after != nil {
		after("", v...)
	}
}

// InfoLogf 输出格式化的 INFO 级别日志到文件和控制台
// format: 格式化字符串
// v: 格式化参数
func (s *SinLog) InfoLogf(format string, v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Infof(format, v...)

	// 使用读锁安全访问回调函数
	s.afterInfoMu.RLock()
	after := s.afterInfo
	s.afterInfoMu.RUnlock()

	if after != nil {
		after(format, v...)
	}
}

// ErrorLog 输出 ERROR 级别日志到文件和控制台
func (s *SinLog) ErrorLog(v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Error(v...)
}

// ErrorLogf 输出格式化的 ERROR 级别日志到文件和控制台
// format: 格式化字符串
// v: 格式化参数
func (s *SinLog) ErrorLogf(format string, v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Errorf(format, v...)
}

// Panic 输出 PANIC 级别日志并panic程序
func (s *SinLog) Panic(v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Panic(v...)
}

// Panicf 输出格式化的 PANIC 级别日志并panic程序
// format: 格式化字符串
// v: 格式化参数
func (s *SinLog) Panicf(format string, v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Panicf(format, v...)
}


// FatalLog 输出 FATAL 级别日志并退出程序
func (s *SinLog) FatalLog(v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Fatal(v...)
}

// FatalLogf 输出格式化的 FATAL 级别日志并退出程序
// format: 格式化字符串
// v: 格式化参数
func (s *SinLog) FatalLogf(format string, v ...any) {
	sugar := s.NewSugaredLogger()
	sugar.Fatalf(format, v...)
}

// RecoverTrace 恢复并打印完整的调用栈信息
// 通常用于 defer recover() 场景
// r: recover() 返回的错误信息
func (s *SinLog) RecoverTrace(r any) {
	maxLine := 32 // ⭐ 改进: 增加追踪层数,显示更完整的调用栈
	var pcs [maxCallerLine]uintptr

	// 跳过前5层调用栈
	n := runtime.Callers(5, pcs[:])
	if n == 0 {
		s.ErrorLog(fmt.Sprintf("recover err: %v (无调用栈信息)", r))
		_ = s.Sync() // ⭐ 改进: 强制同步日志,确保崩溃前日志落盘
		return
	}

	var builder strings.Builder
	builder.WriteString(fmt.Sprintf("recover err: %v\nTraceback (most recent call last):", r))

	// 限制最大行数
	if maxLine > n {
		maxLine = n
	}

	// ⭐ 改进: 使用 CallersFrames 获取更详细的调用栈信息
	frames := runtime.CallersFrames(pcs[:n])
	for {
		frame, more := frames.Next()
		builder.WriteString(fmt.Sprintf("\n    %s:%d +%#x", frame.File, frame.Line, frame.PC))
		if !more {
			break
		}
	}

	s.ErrorLog(builder.String())
	_ = s.Sync() // ⭐ 改进: 强制同步日志,确保崩溃前日志落盘
}

// Sync 同步日志缓冲区到磁盘
// ⭐ 新增: 用于关键位置(如 panic 处理)强制 flush 日志,确保崩溃时日志不丢失
func (s *SinLog) Sync() error {
	// 遍历所有打开的文件句柄,强制同步到磁盘
	mutex.Lock()
	defer mutex.Unlock()

	var lastErr error
	syncCount := 0

	for hour, files := range fileMap {
		for filePath, file := range files {
			if err := file.Sync(); err != nil {
				// 记录同步失败,但不影响其他文件的同步
				fmt.Printf("[日志同步] 失败: hour=%d, file=%s, err=%v\n", hour, filePath, err)
				lastErr = err
			} else {
				syncCount++
			}
		}
	}

	if syncCount > 0 {
		fmt.Printf("[日志同步] ✓ 成功同步 %d 个日志文件\n", syncCount)
	}

	return lastErr
}

// ==================== Logger 创建和管理 ====================

// CustomTimeEncoder 自定义时间编码器（zap 接口实现）
// 将时间格式化为 [YYYY-MM-DD HH:MM:SS] 格式
func CustomTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(formatTime(t))
}

// CustomCallerEncoder 自定义调用者编码器（zap 接口实现）
// 将文件路径简化为最后3部分，与 getShortPath 逻辑一致
func CustomCallerEncoder(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
	shortPath := getShortPath(caller.File)
	enc.AppendString(fmt.Sprintf("%s:%d", shortPath, caller.Line))
}

// NewSugaredLogger 创建或获取 SugaredLogger 实例
// 实现按小时轮转日志文件,同时输出到控制台和文件
// 返回 zap.SugaredLogger 实例用于日志输出
func (s *SinLog) NewSugaredLogger() *zap.SugaredLogger {
	// 确保 logDir 已设置
	if logDir == "" {
		logDir = defaultLogDir
	}

	date := time.Now().Format("2006-01-02 15")

	// 确保路径正确拼接：logDir + path + date.log
	// logDir 已经被 ensureDir 处理过，但需要确保末尾有斜杠
	basePath := logDir
	if !strings.HasSuffix(basePath, "/") && !strings.HasSuffix(basePath, "\\") {
		basePath += "/"
	}

	fullFileName := basePath + s.path + date + ".log"

	hour := time.Now().Hour()
	if hour == 0 {
		hour = 24
	}

	mutex.Lock()
	defer mutex.Unlock()

	// 初始化 map
	if sugaredLoggerMap == nil {
		sugaredLoggerMap = make(map[int]map[string]*zap.SugaredLogger)
		fileMap = make(map[int]map[string]*os.File)
	}

	// 初始化当前小时的 map
	if sugaredLoggerMap[hour] == nil {
		sugaredLoggerMap[hour] = make(map[string]*zap.SugaredLogger)
		fileMap[hour] = make(map[string]*os.File)
	}

	// 清理上一小时的文件
	cleanupPreviousHourFiles(hour - 1)

	// ⭐ v2.9 新增：自动清理过期的日志文件（保留最近 2 天）
	cleanupOldLogs()

	// 如果当前 logger 已存在，直接返回
	if logger := sugaredLoggerMap[hour][fullFileName]; logger != nil {
		return logger
	}

	// 尝试创建新的 logger
	logger, file, err := createNewLogger(fullFileName)
	if err != nil {
		// 文件创建失败，返回只输出到控制台的 logger
		fmt.Printf("创建文件 logger 失败: %v，仅输出到控制台\n", err)
		return createConsoleOnlyLogger()
	}

	sugaredLoggerMap[hour][fullFileName] = logger
	fileMap[hour][fullFileName] = file

	return logger
}

// createConsoleOnlyLogger 创建仅输出到控制台的 logger
// 当文件创建失败时使用此方法创建降级的 logger
// 返回 zap.SugaredLogger 实例
func createConsoleOnlyLogger() *zap.SugaredLogger {
	// 配置编码器
	consoleEncoderConfig := zap.NewProductionEncoderConfig()
	consoleEncoderConfig.EncodeTime = CustomTimeEncoder
	consoleEncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	consoleEncoderConfig.EncodeCaller = CustomCallerEncoder

	// 创建仅控制台的核心
	core := zapcore.NewCore(
		zapcore.NewConsoleEncoder(consoleEncoderConfig),
		zapcore.AddSync(os.Stdout),
		zapcore.InfoLevel,
	)

	// 创建 logger
	// AddCallerSkip(2) 跳过2层包装:
	// 1. 用户代码调用 common.InfoLog
	// 2. common.InfoLog 调用 log.InfoLog (common.go)
	// 3. log.InfoLog 调用 sinLog.InfoLog (logger.go)
	logger := zap.New(core,
		zap.AddStacktrace(zap.ErrorLevel),
		zap.AddCaller(),
		zap.AddCallerSkip(2),
	).Sugar()

	return logger
}

// cleanupPreviousHourFiles 清理上一小时的文件资源
// hour: 上一小时的小时数
// 自动关闭文件句柄并释放资源
func cleanupPreviousHourFiles(hour int) {
	if hour <= 0 {
		return
	}

	if fileMap[hour] != nil {
		for _, file := range fileMap[hour] {
			_ = file.Close()
		}
		fileMap[hour] = nil
		sugaredLoggerMap[hour] = nil
	}
}

// createNewLogger 创建新的 logger 实例
// 同时配置控制台和文件输出
// filename: 日志文件完整路径
// 返回 logger 实例、文件句柄和错误
func createNewLogger(filename string) (*zap.SugaredLogger, *os.File, error) {
	// 打开日志文件
	logfile, err := os.OpenFile(filename, os.O_WRONLY|os.O_APPEND|os.O_CREATE, filePerm)
	if err != nil {
		return nil, nil, fmt.Errorf("打开日志文件失败: %w", err)
	}

	// 配置编码器
	consoleEncoderConfig := zap.NewProductionEncoderConfig()
	consoleEncoderConfig.EncodeTime = CustomTimeEncoder
	consoleEncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	consoleEncoderConfig.EncodeCaller = CustomCallerEncoder

	fileEncoderConfig := zap.NewProductionEncoderConfig()
	fileEncoderConfig.EncodeTime = CustomTimeEncoder
	fileEncoderConfig.EncodeLevel = zapcore.CapitalLevelEncoder
	fileEncoderConfig.EncodeCaller = CustomCallerEncoder

	// 创建带锁的文件写入器，提高并发性能
	fileWriteSync := zapcore.AddSync(zapcore.Lock(logfile))

	// 创建核心（同时输出到控制台和文件）
	core := zapcore.NewTee(
		zapcore.NewCore(
			zapcore.NewConsoleEncoder(consoleEncoderConfig),
			zapcore.AddSync(os.Stdout),
			zapcore.InfoLevel,
		),
		zapcore.NewCore(
			zapcore.NewConsoleEncoder(fileEncoderConfig),
			fileWriteSync,
			zapcore.InfoLevel,
		),
	)

	// 创建 logger
	// AddCallerSkip(2) 跳过2层包装:
	// 1. 用户代码调用 common.InfoLog
	// 2. common.InfoLog 调用 log.InfoLog (common.go)
	// 3. log.InfoLog 调用 sinLog.InfoLog (logger.go)
	logger := zap.New(core,
		zap.AddStacktrace(zap.ErrorLevel),
		zap.AddCaller(),
		zap.AddCallerSkip(2),
	).Sugar()

	return logger, logfile, nil
}

// ==================== 全局公开函数 ====================
// 以下函数使用默认的 sinLog 实例，提供便捷的日志调用方式

// Print 输出信息到控制台（包含时间、文件和行号）
func Print(v ...any) {
	sinLog.Print(v...)
}

// Printf 格式化输出信息到控制台（包含时间、文件和行号）
func Printf(format string, v ...any) {
	sinLog.Printf(format, v...)
}

// DebugLog 输出 DEBUG 级别日志（使用默认日志实例）
func DebugLog(v ...any) {
	sinLog.DebugLog(v...)
}

// DebugLogf 输出格式化的 DEBUG 级别日志（使用默认日志实例）
func DebugLogf(format string, v ...any) {
	sinLog.DebugLogf(format, v...)
}

// InfoLog 输出 INFO 级别日志（使用默认日志实例）
func InfoLog(v ...any) {
	sinLog.InfoLog(v...)
}

// InfoLogf 输出格式化的 INFO 级别日志（使用默认日志实例）
func InfoLogf(format string, v ...any) {
	sinLog.InfoLogf(format, v...)
}

// ErrorLog 输出 ERROR 级别日志（使用默认日志实例）
func ErrorLog(v ...any) {
	sinLog.ErrorLog(v...)
}

// ErrorLogf 输出格式化的 ERROR 级别日志（使用默认日志实例）
func ErrorLogf(format string, v ...any) {
	sinLog.ErrorLogf(format, v...)
}

// WarnLog 输出 WARN 级别日志（使用默认日志实例）
func WarnLog(v ...any) {
	sinLog.WarnLog(v...)
}

// WarnLogf 输出格式化的 WARN 级别日志（使用默认日志实例）
func WarnLogf(format string, v ...any) {
	sinLog.WarnLogf(format, v...)
}

// Panic 输出 PANIC 级别日志并panic程序（使用默认日志实例）
func Panic(v ...any) {
	sinLog.Panic(v...)
}

// Panicf 输出格式化的 PANIC 级别日志并panic程序（使用默认日志实例）
func Panicf(format string, v ...any) {
	sinLog.Panicf(format, v...)
}


// FatalLog 输出 FATAL 级别日志并退出程序（使用默认日志实例）
func FatalLog(v ...any) {
	sinLog.FatalLog(v...)
}

// FatalLogf 输出格式化的 FATAL 级别日志并退出程序（使用默认日志实例）
func FatalLogf(format string, v ...any) {
	sinLog.FatalLogf(format, v...)
}

// RecoverTrace 恢复并打印调用栈（使用默认日志实例）
// 通常用于 defer recover() 场景
func RecoverTrace(r any) {
	sinLog.RecoverTrace(r)
}

// Sync 同步日志缓冲区到磁盘
// ⭐ 新增: 用于关键位置(如 panic 处理)强制 flush 日志,确保崩溃时日志不丢失
func Sync() error {
	return sinLog.Sync()
}

// ==================== 日志文件清理 ====================

// cleanupOldLogs 清理过期的日志文件
// ⭐ v2.9 新增：自动清理超过保留期限的日志文件
// ⭐ v3.0 修复：改进错误处理，使用高效排序算法
// ⭐ v3.1 修复：使用原子操作保护 lastCleanupDate，确保并发安全
// 保留策略：保留最近 2 天的日志文件（约 48 个小时文件）
// 清理时机：在 0 点和 12 点（每 12 小时）执行一次
func cleanupOldLogs() {
	// 确保 logDir 已设置
	if logDir == "" {
		return
	}

	// 获取当前日期和时间
	currentDate := time.Now().Format("2006-01-02")
	hour := time.Now().Hour()

	// 只在 0 点或 12 点执行清理，且每天只清理一次
	if hour != 0 && hour != 12 {
		return
	}

	// 使用原子操作读取上次清理日期
	lastDate := ""
	if v := lastCleanupDate.Load(); v != nil {
		lastDate = v.(string)
	}

	// 如果今天已经清理过，跳过
	if lastDate == currentDate {
		return
	}

	// 使用原子操作标记今天已清理（在清理前标记，避免并发重复执行）
	lastCleanupDate.Store(currentDate)

	// 读取日志目录
	files, err := os.ReadDir(logDir)
	if err != nil {
		// ⭐ v3.0 修复：记录错误，便于排查问题
		fmt.Printf("[日志清理] 读取日志目录失败: %v\n", err)
		return
	}

	// 收集所有 .log 文件
	type logFileInfo struct {
		name    string
		modTime time.Time
	}
	var logFiles []logFileInfo
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".log") {
			info, err := file.Info()
			if err != nil {
				continue
			}
			logFiles = append(logFiles, logFileInfo{
				name:    file.Name(),
				modTime: info.ModTime(),
			})
		}
	}

	// ⭐ v3.0 修复：添加调试信息，便于排查问题
	fmt.Printf("[日志清理] 找到 %d 个日志文件，限制: %d\n", len(logFiles), maxLogFiles)

	// 如果文件数量未超过限制，无需清理
	if len(logFiles) <= maxLogFiles {
		return
	}

	// ⭐ v3.0 修复：使用 sort.Slice 替代冒泡排序（O(n log n) vs O(n²)）
	sort.Slice(logFiles, func(i, j int) bool {
		return logFiles[i].modTime.Before(logFiles[j].modTime)
	})

	// 删除超过保留期限的文件
	deletedCount := 0
	cutoffTime := time.Now().AddDate(0, 0, -2) // 2 天前

	for _, lf := range logFiles {
		if lf.modTime.Before(cutoffTime) {
			filePath := filepath.Join(logDir, lf.name)
			if err := os.Remove(filePath); err == nil {
				deletedCount++
				fmt.Printf("[日志清理] 删除: %s (修改时间: %s)\n", lf.name, lf.modTime.Format("2006-01-02 15:04:05"))
			} else {
				fmt.Printf("[日志清理] 删除失败: %s - %v\n", lf.name, err)
			}
		}
	}

	if deletedCount > 0 {
		fmt.Printf("[日志清理] ✓ 删除了 %d 个超过 2 天的日志文件\n", deletedCount)
	} else {
		fmt.Printf("[日志清理] 没有需要清理的日志文件\n")
	}
}
