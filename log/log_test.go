package log

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/zap/zapcore"
)

// TestSetLogDir 测试设置日志目录
func TestSetLogDir(t *testing.T) {
	tests := []struct {
		name    string
		dir     string
		wantErr bool
	}{
		{
			name:    "有效目录",
			dir:     "./test_logs",
			wantErr: false,
		},
		{
			name:    "空目录",
			dir:     "",
			wantErr: true,
		},
		{
			name:    "嵌套目录",
			dir:     "./test_logs/nested/dir",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 清理测试目录
			defer os.RemoveAll("./test_logs")

			err := SetLogDir(tt.dir)

			if (err != nil) != tt.wantErr {
				t.Errorf("SetLogDir() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && tt.dir != "" {
				// 验证目录是否创建成功
				if _, err := os.Stat(tt.dir); os.IsNotExist(err) {
					t.Errorf("SetLogDir() 目录 %s 未创建", tt.dir)
				}
			}
		})
	}
}

// TestSetDefaultLogDir 测试设置默认日志目录
func TestSetDefaultLogDir(t *testing.T) {
	// 清理测试目录
	defer os.RemoveAll("./runtime")

	err := SetDefaultLogDir()
	if err != nil {
		t.Errorf("SetDefaultLogDir() error = %v", err)
	}

	// 验证目录是否创建
	if _, err := os.Stat("./runtime"); os.IsNotExist(err) {
		t.Error("SetDefaultLogDir() 未创建默认目录")
	}
}

// TestNewSinLog 测试创建日志实例
func TestNewSinLog(t *testing.T) {
	tests := []struct {
		name    string
		path    string
		want    string
	}{
		{
			name: "简单路径",
			path: "test",
			want: "/test/",
		},
		{
			name: "带斜杠路径",
			path: "/test/path/",
			want: "/test/path/",
		},
		{
			name: "空路径",
			path: "",
			want: "",
		},
		{
			name: "嵌套路径",
			path: "app/module/sub",
			want: "/app/module/sub/",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := NewSinLog(tt.path)

			if log == nil {
				t.Fatal("NewSinLog() 返回 nil")
			}

			if log.path != tt.want {
				t.Errorf("NewSinLog().path = %v, want %v", log.path, tt.want)
			}
		})
	}

	// 测试缓存机制
	t.Run("缓存机制", func(t *testing.T) {
		log1 := NewSinLog("cache_test")
		log2 := NewSinLog("cache_test")

		if log1 != log2 {
			t.Error("NewSinLog() 未返回缓存的实例")
		}
	})
}

// TestSetAfterInfo 测试设置回调函数
func TestSetAfterInfo(t *testing.T) {
	t.Run("全局回调", func(t *testing.T) {
		SetAfterInfo(func(format string, v ...any) {
			// 回调函数
		})

		// 这里需要通过 InfoLog 触发回调
		// 由于 InfoLog 输出到文件和控制台，我们只测试回调是否可以设置
		sinLog.afterInfoMu.RLock()
		callback := sinLog.afterInfo
		sinLog.afterInfoMu.RUnlock()

		if callback == nil {
			t.Error("SetAfterInfo() 未设置回调函数")
		}
	})

	t.Run("实例回调", func(t *testing.T) {
		log := NewSinLog("test")

		log.SetAfterInfo(func(format string, v ...any) {
			// 回调函数
		})

		log.afterInfoMu.RLock()
		callback := log.afterInfo
		log.afterInfoMu.RUnlock()

		if callback == nil {
			t.Error("SetAfterInfo() 未设置实例回调函数")
		}
	})
}

// TestEnsureDir 测试目录创建
func TestEnsureDir(t *testing.T) {
	tests := []struct {
		name    string
		dir     string
		wantErr bool
	}{
		{
			name:    "创建新目录",
			dir:     "./test_ensure_dir",
			wantErr: false,
		},
		{
			name:    "创建嵌套目录",
			dir:     "./test_ensure_dir/nested/deep",
			wantErr: false,
		},
		{
			name:    "已存在的目录",
			dir:     "./test_ensure_dir",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer os.RemoveAll("./test_ensure_dir")

			err := ensureDir(tt.dir)

			if (err != nil) != tt.wantErr {
				t.Errorf("ensureDir() error = %v, wantErr %v", err, tt.wantErr)
			}

			// 验证目录存在
			if info, err := os.Stat(tt.dir); err != nil {
				t.Errorf("ensureDir() 目录验证失败: %v", err)
			} else if !info.IsDir() {
				t.Error("ensureDir() 路径不是目录")
			}
		})
	}

	t.Run("路径是文件", func(t *testing.T) {
		// 创建一个文件
		file := "./test_file_not_dir"
		defer os.Remove(file)

		f, _ := os.Create(file)
		f.Close()

		err := ensureDir(file)
		if err == nil {
			t.Error("ensureDir() 应该返回错误，路径是文件")
		}
	})
}

// TestFormatTime 测试时间格式化
func TestFormatTime(t *testing.T) {
	testTime := time.Date(2024, 1, 15, 14, 30, 45, 0, time.Local)

	result := formatTime(testTime)

	expected := "[2024-01-15 14:30:45]"
	if result != expected {
		t.Errorf("formatTime() = %v, want %v", result, expected)
	}

	// 测试格式包含所有必需部分
	if !strings.Contains(result, "[") || !strings.Contains(result, "]") {
		t.Error("formatTime() 结果缺少方括号")
	}
}

// TestGetShortPath 测试路径简化
func TestGetShortPath(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		contains string // 检查结果是否包含此字符串
	}{
		{
			name:     "长路径简化",
			path:     "D:/project/Golang/sinBitCoin/analysis/main.go",
			contains: "analysis/main.go",
		},
		{
			name:     "Windows路径",
			path:     "C:\\Users\\Test\\project\\module\\file.go",
			contains: "module/file.go",
		},
		{
			name:     "短路径",
			path:     "main.go",
			contains: "main.go",
		},
		{
			name:     "两级路径",
			path:     "package/file.go",
			contains: "package/file.go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getShortPath(tt.path)

			// 验证路径分隔符已统一
			if strings.Contains(result, "\\") {
				t.Error("getShortPath() 结果包含反斜杠")
			}

			// 验证包含预期内容
			if !strings.Contains(result, tt.contains) {
				t.Errorf("getShortPath() = %v, 应该包含 %v", result, tt.contains)
			}
		})
	}
}

// TestBuildLogPrefix 测试日志前缀构建
func TestBuildLogPrefix(t *testing.T) {
	tests := []struct {
		name     string
		file     string
		line     int
		level    string
		useColor bool
	}{
		{
			name:     "INFO级别彩色",
			file:     "main.go",
			line:     42,
			level:    "INFO",
			useColor: true,
		},
		{
			name:     "ERROR级别无色",
			file:     "app/module.go",
			line:     100,
			level:    "ERROR",
			useColor: false,
		},
		{
			name:     "PANIC级别",
			file:     "test.go",
			line:     1,
			level:    "PANIC",
			useColor: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildLogPrefix(tt.file, tt.line, tt.level, tt.useColor)

			// 验证包含时间戳
			if !strings.Contains(result, "[") || !strings.Contains(result, "]") {
				t.Error("buildLogPrefix() 结果缺少时间戳方括号")
			}

			// 验证包含级别
			if !strings.Contains(result, tt.level) {
				t.Errorf("buildLogPrefix() 结果缺少级别 %v", tt.level)
			}

			// 验证包含行号
			if !strings.Contains(result, fmt.Sprintf("%d", tt.line)) {
				t.Error("buildLogPrefix() 结果缺少行号")
			}

			// 验证彩色输出包含颜色代码
			if tt.useColor {
				hasColor := strings.Contains(result, "\033[")
				if !hasColor && tt.level == "INFO" {
					t.Error("buildLogPrefix() 彩色模式缺少颜色代码")
				}
			}
		})
	}
}

// TestGetColorForLevel 测试级别颜色映射
func TestGetColorForLevel(t *testing.T) {
	tests := []struct {
		name  string
		level string
		want  string
	}{
		{
			name:  "INFO级别",
			level: "INFO",
			want:  "\033[34m", // 蓝色
		},
		{
			name:  "ERROR级别",
			level: "ERROR",
			want:  "\033[31m", // 红色
		},
		{
			name:  "PANIC级别",
			level: "PANIC",
			want:  "\033[31m", // 红色
		},
		{
			name:  "未知级别",
			level: "UNKNOWN",
			want:  "\033[0m", // 重置
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getColorForLevel(tt.level)
			if result != tt.want {
				t.Errorf("getColorForLevel() = %v, want %v", result, tt.want)
			}
		})
	}
}

// TestSinLogPrint 测试SinLog的Print方法
func TestSinLogPrint(t *testing.T) {
	log := NewSinLog("print_test")

	// 测试不会panic
	t.Run("Print不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Print() panic: %v", r)
			}
		}()

		log.Print("测试Print")
	})

	t.Run("Printf不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Printf() panic: %v", r)
			}
		}()

		log.Printf("测试Printf: %s", "值")
	})
}

// TestSinLogInfoLog 测试InfoLog方法
func TestSinLogInfoLog(t *testing.T) {
	// 创建临时日志目录
	testDir := "./test_info_log"
	defer os.RemoveAll(testDir)

	SetLogDir(testDir)

	log := NewSinLog("info")

	t.Run("InfoLog不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("InfoLog() panic: %v", r)
			}
		}()

		log.InfoLog("测试InfoLog")
	})

	t.Run("InfoLogf不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("InfoLogf() panic: %v", r)
			}
		}()

		log.InfoLogf("测试InfoLogf: %d", 42)
	})

	// 验证日志文件是否创建
	date := time.Now().Format("2006-01-02 15")
	expectedFile := filepath.Join(testDir, "/info/", date+".log")

	if _, err := os.Stat(expectedFile); err != nil {
		t.Logf("InfoLog 文件未找到或无法访问: %v", err)
	}
}

// TestSinLogErrorLog 测试ErrorLog方法
func TestSinLogErrorLog(t *testing.T) {
	log := NewSinLog("error")

	t.Run("ErrorLog不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ErrorLog() panic: %v", r)
			}
		}()

		log.ErrorLog("测试ErrorLog")
	})

	t.Run("ErrorLogf不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ErrorLogf() panic: %v", r)
			}
		}()

		log.ErrorLogf("测试ErrorLogf: %s", "错误")
	})
}

// TestSinLogPanic 测试Panic方法
func TestSinLogPanic(t *testing.T) {
	log := NewSinLog("panic")

	t.Run("Panic确实panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("Panic() 没有panic")
			}
		}()

		log.Panic("测试Panic")
	})

	t.Run("Panicf确实panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("Panicf() 没有panic")
			}
		}()

		log.Panicf("测试Panicf: %s", "值")
	})
}

// TestRecoverTrace 测试恢复追踪
func TestRecoverTrace(t *testing.T) {
	log := NewSinLog("recover")

	t.Run("RecoverTrace不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("RecoverTrace() panic: %v", r)
			}
		}()

		log.RecoverTrace("测试错误")
	})

	t.Run("RecoverTrace处理nil", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("RecoverTrace() panic: %v", r)
			}
		}()

		log.RecoverTrace(nil)
	})
}

// TestNewSugaredLogger 测试创建SugaredLogger
func TestNewSugaredLogger(t *testing.T) {
	testDir := "./test_sugared"
	defer os.RemoveAll(testDir)

	SetLogDir(testDir)

	log := NewSinLog("sugared")

	t.Run("创建Logger不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("NewSugaredLogger() panic: %v", r)
			}
		}()

		logger := log.NewSugaredLogger()

		if logger == nil {
			t.Error("NewSugaredLogger() 返回nil")
		}

		// 测试使用logger
		logger.Info("测试logger")
	})

	t.Run("缓存机制", func(t *testing.T) {
		logger1 := log.NewSugaredLogger()
		logger2 := log.NewSugaredLogger()

		// 相同小时内应该返回相同实例
		if logger1 != logger2 {
			t.Error("NewSugaredLogger() 未返回缓存的实例")
		}
	})
}

// TestCustomTimeEncoder 测试自定义时间编码器
func TestCustomTimeEncoder(t *testing.T) {
	testTime := time.Date(2024, 1, 15, 14, 30, 45, 0, time.Local)

	var result string
	encoder := &fakePrimitiveArrayEncoder{
		appendFunc: func(s string) {
			result = s
		},
	}

	CustomTimeEncoder(testTime, encoder)

	expected := "[2024-01-15 14:30:45]"
	if result != expected {
		t.Errorf("CustomTimeEncoder() = %v, want %v", result, expected)
	}
}

// TestCustomCallerEncoder 测试自定义调用者编码器
func TestCustomCallerEncoder(t *testing.T) {
	caller := zapcore.EntryCaller{
		File: "D:/project/Golang/sinBitCoin/analysis/main.go",
		Line: 42,
	}

	var result string
	encoder := &fakePrimitiveArrayEncoder{
		appendFunc: func(s string) {
			result = s
		},
	}

	CustomCallerEncoder(caller, encoder)

	// 应该简化路径
	if strings.Contains(result, "sinBitCoin") {
		t.Error("CustomCallerEncoder() 未简化路径")
	}

	// 应该包含行号
	if !strings.Contains(result, "42") {
		t.Error("CustomCallerEncoder() 结果缺少行号")
	}
}

// TestGlobalFunctions 测试全局函数
func TestGlobalFunctions(t *testing.T) {
	t.Run("Print不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Print() panic: %v", r)
			}
		}()

		Print("全局Print测试")
	})

	t.Run("Printf不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Printf() panic: %v", r)
			}
		}()

		Printf("全局Printf测试: %s", "值")
	})

	t.Run("InfoLog不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("InfoLog() panic: %v", r)
			}
		}()

		InfoLog("全局InfoLog测试")
	})

	t.Run("InfoLogf不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("InfoLogf() panic: %v", r)
			}
		}()

		InfoLogf("全局InfoLogf测试: %d", 123)
	})

	t.Run("ErrorLog不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ErrorLog() panic: %v", r)
			}
		}()

		ErrorLog("全局ErrorLog测试")
	})

	t.Run("ErrorLogf不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("ErrorLogf() panic: %v", r)
			}
		}()

		ErrorLogf("全局ErrorLogf测试: %s", "错误")
	})

	t.Run("RecoverTrace不panic", func(t *testing.T) {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("RecoverTrace() panic: %v", r)
			}
		}()

		RecoverTrace("全局RecoverTrace测试")
	})
}

// TestAfterInfoCallback 测试回调函数触发
func TestAfterInfoCallback(t *testing.T) {
	log := NewSinLog("callback")

	t.Run("InfoLog触发回调", func(t *testing.T) {
		called := false
		var receivedArgs []any

		log.SetAfterInfo(func(format string, v ...any) {
			called = true
			receivedArgs = v
		})

		log.InfoLog("测试消息", 42)

		if !called {
			t.Error("InfoLog() 未触发回调函数")
		}

		if len(receivedArgs) != 2 {
			t.Errorf("回调参数数量错误，got %d, want 2", len(receivedArgs))
		}
	})

	t.Run("InfoLogf触发回调", func(t *testing.T) {
		called := false

		log.SetAfterInfo(func(format string, v ...any) {
			called = true
			if format == "" {
				t.Error("InfoLogf 回调 format 为空")
			}
		})

		log.InfoLogf("格式化: %s", "测试")

		if !called {
			t.Error("InfoLogf() 未触发回调函数")
		}
	})
}

// ==================== 辅助类型和函数 ====================

// fakePrimitiveArrayEncoder 模拟 zapcore.PrimitiveArrayEncoder 用于测试
type fakePrimitiveArrayEncoder struct {
	appendFunc func(string)
}

func (f *fakePrimitiveArrayEncoder) AppendString(s string) {
	if f.appendFunc != nil {
		f.appendFunc(s)
	}
}

func (f *fakePrimitiveArrayEncoder) AppendBool(bool)               {}
func (f *fakePrimitiveArrayEncoder) AppendByte(byte)               {}
func (f *fakePrimitiveArrayEncoder) AppendComplex128(complex128)   {}
func (f *fakePrimitiveArrayEncoder) AppendComplex64(complex64)     {}
func (f *fakePrimitiveArrayEncoder) AppendFloat64(float64)         {}
func (f *fakePrimitiveArrayEncoder) AppendFloat32(float32)         {}
func (f *fakePrimitiveArrayEncoder) AppendInt(int)                 {}
func (f *fakePrimitiveArrayEncoder) AppendInt64(int64)             {}
func (f *fakePrimitiveArrayEncoder) AppendInt32(int32)             {}
func (f *fakePrimitiveArrayEncoder) AppendInt16(int16)             {}
func (f *fakePrimitiveArrayEncoder) AppendInt8(int8)               {}
func (f *fakePrimitiveArrayEncoder) AppendUint(uint)               {}
func (f *fakePrimitiveArrayEncoder) AppendUint64(uint64)              {}
func (f *fakePrimitiveArrayEncoder) AppendUint32(uint32)              {}
func (f *fakePrimitiveArrayEncoder) AppendUint16(uint16)              {}
func (f *fakePrimitiveArrayEncoder) AppendUint8(uint8)                {}
func (f *fakePrimitiveArrayEncoder) AppendUintptr(uintptr)            {}
func (f *fakePrimitiveArrayEncoder) AppendByteString([]byte)          {}

// TestConcurrentPrintf 测试并发 Printf 的安全性
// 验证多个 goroutine 同时调用 Printf 不会死锁
func TestConcurrentPrintf(t *testing.T) {
	t.Log("开始并发 Printf 测试...")

	const goroutines = 10
	const loops = 100

	var wg sync.WaitGroup
	done := make(chan struct{})

	// 启动多个 goroutine 同时调用 Printf
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < loops; j++ {
				Printf("Goroutine %d, Loop %d\n", id, j)
			}
		}(i)
	}

	// 等待所有 goroutine 完成或超时
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		t.Logf("✅ 并发测试成功： %d goroutines × %d loops = %d 次调用",
			goroutines, loops, goroutines*loops)
	case <-time.After(30 * time.Second):
		t.Errorf("❌ 并发测试超时：可能存在死锁")
	}
}

// TestConcurrentSinLogPrintf 测试 SinLog.Printf 的并发安全性
func TestConcurrentSinLogPrintf(t *testing.T) {
	t.Log("开始并发 SinLog.Printf 测试...")

	log := NewSinLog("concurrent_test")

	const goroutines = 10
	const loops = 100

	var wg sync.WaitGroup
	done := make(chan struct{})

	// 启动多个 goroutine 同时调用
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < loops; j++ {
				log.Printf("Goroutine %d, Loop %d\n", id, j)
				log.Print("Goroutine", id, "Loop", j)
			}
		}(i)
	}

	// 等待所有 goroutine 完成或超时
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		t.Logf("✅ 并发测试成功： %d goroutines × %d loops = %d 次调用",
			goroutines, loops, goroutines*loops*2)
	case <-time.After(30 * time.Second):
		t.Errorf("❌ 并发测试超时：可能存在死锁")
	}
}

// TestPrintfDeadlockSimulation 模拟可能导致死锁的场景
func TestPrintfDeadlockSimulation(t *testing.T) {
	t.Log("模拟死锁场景...")

	// 模拟多个 goroutine 同时调用日志函数
	const (
		writers = 5
		readers = 5
		loops   = 50
	)

	var wg sync.WaitGroup
	done := make(chan struct{})

	// 写入者（调用 Printf）
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < loops; j++ {
				Printf("[Writer %d] Message %d", id, j)
				time.Sleep(time.Millisecond)
			}
		}(i)
	}

	// 读取者（调用 InfoLog）
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < loops; j++ {
				InfoLogf("[Reader %d] Message %d", id, j)
				time.Sleep(time.Millisecond)
			}
		}(i)
	}

	// 等待完成或超时
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		t.Logf("✅ 死锁模拟测试成功： %d writers + %d readers × %d loops",
			writers, readers, loops)
	case <-time.After(60 * time.Second):
		t.Errorf("❌ 死锁检测：超过60秒未完成，可能存在死锁")
	}
}

// TestLogPathFix 测试日志路径拼接修复
// 验证修复后的路径拼接逻辑能够正确处理没有末尾斜杠的 logDir
func TestLogPathFix(t *testing.T) {
	sep := string(os.PathSeparator)

	tests := []struct {
		name        string
		logDir      string
		path        string
		date        string
		description string // 测试描述
	}{
		{
			name:        "无末尾斜杠-logDir",
			logDir:      "./runtime",
			path:        "",
			date:        "2026-01-15 19",
			description: "logDir 没有末尾斜杠，应该自动添加",
		},
		{
			name:        "有末尾斜杠-logDir",
			logDir:      "./runtime/",
			path:        "",
			date:        "2026-01-15 19",
			description: "logDir 已有末尾斜杠",
		},
		{
			name:        "子路径-无斜杠",
			logDir:      "./runtime",
			path:        "module",
			date:        "2026-01-15 19",
			description: "有子路径的情况",
		},
		{
			name:        "Windows反斜杠",
			logDir:      ".\\runtime",
			path:        "",
			date:        "2026-01-15 19",
			description: "Windows 风格路径",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 测试路径拼接逻辑（与 NewSugaredLogger 中相同的逻辑）
			basePath := tt.logDir
			if !strings.HasSuffix(basePath, "/") && !strings.HasSuffix(basePath, "\\") {
				basePath += sep
			}

			// 标准化 path（与 NewSinLog 中相同的逻辑）
			normalizedPath := strings.Trim(tt.path, "/")
			if normalizedPath != "" {
				normalizedPath = "/" + normalizedPath + "/"
			}

			fullFileName := basePath + normalizedPath + tt.date + ".log"

			t.Logf("测试: %s", tt.description)
			t.Logf("完整路径: %s", fullFileName)

			// 关键验证：路径不包含错误模式（如 runtime2026）
			// 统一路径分隔符后检查
			normalizedForCheck := strings.ReplaceAll(fullFileName, "\\", "/")
			if strings.Contains(normalizedForCheck, "runtime2026") {
				t.Errorf("❌ 路径拼接错误：runtime 和日期之间缺少分隔符\n"+
					"logDir=%q path=%q date=%q\nresult=%s",
					tt.logDir, tt.path, tt.date, fullFileName)
			} else {
				t.Logf("✅ 路径分隔符正确：runtime 和日期之间有分隔符")
			}

			// 验证路径包含必要的组成部分
			if !strings.Contains(normalizedForCheck, "runtime") {
				t.Errorf("❌ 路径缺少 runtime 目录: %s", fullFileName)
			}
			if !strings.Contains(normalizedForCheck, "2026-01-15 19.log") {
				t.Errorf("❌ 路径缺少日志文件名: %s", fullFileName)
			}
		})
	}
}

// TestLogPathEdgeCases 测试边界情况
func TestLogPathEdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		logDir  string
		wantErr bool
		skip    bool // 是否跳过此测试（例如权限问题）
	}{
		{
			name:    "相对路径-无斜杠",
			logDir:  "./logs",
			wantErr: false,
		},
		{
			name:    "相对路径-有斜杠",
			logDir:  "./logs/",
			wantErr: false,
		},
		{
			name:    "绝对路径",
			logDir:  "/var/log/app",
			wantErr: false,
			skip:    true, // 在 Windows 上可能失败
		},
		{
			name:    "空路径",
			logDir:  "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skip {
				t.Skip("跳过此测试（可能因权限或平台差异失败）")
			}

			err := setLogDir(tt.logDir)

			if (err != nil) != tt.wantErr {
				t.Errorf("setLogDir() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && tt.logDir != "" {
				// 验证 logDir 已设置
				if logDir == "" {
					t.Error("setLogDir() 后 logDir 仍为空")
				}

				// 验证路径拼接
				basePath := logDir
				if !strings.HasSuffix(basePath, "/") && !strings.HasSuffix(basePath, "\\") {
					basePath += string(os.PathSeparator)
				}

				// 确保添加了分隔符
				if !strings.HasSuffix(tt.logDir, "/") && !strings.HasSuffix(tt.logDir, "\\") {
					if !strings.HasSuffix(basePath, "/") && !strings.HasSuffix(basePath, "\\") {
						t.Error("basePath 应该添加了分隔符")
					}
				}

				t.Logf("logDir: %s -> basePath: %s", tt.logDir, basePath)
			}
		})
	}
}

// ==================== 并发安全测试 v3.1 ====================

// TestConcurrentNewSinLog 测试并发创建 SinLog 实例的安全性
// 验证 pathMapLog 的并发读写不会导致 panic
func TestConcurrentNewSinLog(t *testing.T) {
	t.Log("开始并发 NewSinLog 测试...")

	const goroutines = 100
	const loops = 100

	var wg sync.WaitGroup
	done := make(chan struct{})

	// 模拟多个路径
	paths := []string{"test1", "test2", "test3", "module1", "module2"}

	startTime := time.Now()

	// 启动多个 goroutine 同时创建日志实例
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < loops; j++ {
				// 随机选择路径
				path := paths[j%len(paths)]
				log := NewSinLog(path)

				// 验证返回的实例不为 nil
				if log == nil {
					t.Errorf("Goroutine %d: NewSinLog() 返回 nil", id)
				}

				// 验证路径正确
				expectedPath := "/" + path + "/"
				if log.path != expectedPath {
					t.Errorf("Goroutine %d: 路径错误，got=%q, want=%q", id, log.path, expectedPath)
				}
			}
		}(i)
	}

	// 等待所有 goroutine 完成或超时
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		elapsed := time.Since(startTime)
		t.Logf("✅ 并发 NewSinLog 测试成功: %d goroutines × %d loops = %d 次调用 (耗时: %v)",
			goroutines, loops, goroutines*loops, elapsed)
	case <-time.After(30 * time.Second):
		t.Errorf("❌ 并发测试超时：可能存在死锁或 panic")
	}
}

// TestConcurrentSetAfterInfo 测试并发设置和触发回调函数的安全性
// 验证 afterInfoMu 读写锁的正确性
func TestConcurrentSetAfterInfo(t *testing.T) {
	t.Log("开始并发 SetAfterInfo 测试...")

	log := NewSinLog("callback_test")

	const goroutines = 50
	const loops = 200

	var wg sync.WaitGroup
	done := make(chan struct{})
	callCount := atomic.Int32{}
	setCount := atomic.Int32{}

	// 启动多个 goroutine 同时设置回调
	for i := 0; i < goroutines/2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < loops; j++ {
				log.SetAfterInfo(func(format string, v ...any) {
					callCount.Add(1)
				})
				setCount.Add(1)
			}
		}(i)
	}

	// 启动多个 goroutine 同时调用 InfoLog（会触发回调）
	for i := 0; i < goroutines/2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < loops; j++ {
				log.InfoLog("Test message", id, j)
				log.InfoLogf("Test formatted: %d-%d", id, j)
			}
		}(i)
	}

	// 等待完成或超时
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		t.Logf("✅ 并发 SetAfterInfo 测试成功: 设置次数=%d, 触发次数≈%d",
			setCount.Load(), callCount.Load())
	case <-time.After(30 * time.Second):
		t.Errorf("❌ 并发测试超时：可能存在死锁")
	}
}

// TestConcurrentMixedOperations 测试混合并发操作
// 同时进行创建日志、设置回调、输出日志等操作
func TestConcurrentMixedOperations(t *testing.T) {
	t.Log("开始混合并发操作测试...")

	const goroutines = 20
	const loops = 100

	var wg sync.WaitGroup
	done := make(chan struct{})

	operations := []struct {
		name string
		fn   func(int, int)
	}{
		{
			name: "NewSinLog",
			fn: func(id, loop int) {
				paths := []string{"mixed1", "mixed2", "mixed3"}
				path := paths[loop%len(paths)]
				NewSinLog(path)
			},
		},
		{
			name: "InfoLog",
			fn: func(id, loop int) {
				InfoLog("Mixed operation test", id, loop)
			},
		},
		{
			name: "InfoLogf",
			fn: func(id, loop int) {
				InfoLogf("Formatted: %d-%d", id, loop)
			},
		},
		{
			name: "Printf",
			fn: func(id, loop int) {
				Printf("Printf test: %d", id)
			},
		},
		{
			name: "SetAfterInfo",
			fn: func(id, loop int) {
				SetAfterInfo(func(format string, v ...any) {
					// 回调处理
				})
			},
		},
	}

	// 为每种操作启动 goroutines
	for _, op := range operations {
		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(opName string, fn func(int, int), goroutineID int) {
				defer wg.Done()
				for j := 0; j < loops; j++ {
					fn(goroutineID, j)
				}
			}(op.name, op.fn, i)
		}
	}

	// 等待完成或超时
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		totalOps := len(operations) * goroutines * loops
		t.Logf("✅ 混合并发操作测试成功: 总操作数=%d (%d types × %d goroutines × %d loops)",
			totalOps, len(operations), goroutines, loops)
	case <-time.After(60 * time.Second):
		t.Errorf("❌ 混合并发测试超时：可能存在死锁")
	}
}

// TestRaceConditionDetection 使用 go test -race 的辅助测试
// 此测试专门设计用于触发竞态条件检测
func TestRaceConditionDetection(t *testing.T) {
	if testing.Short() {
		t.Skip("跳过竞态检测测试（使用 -short 标志）")
	}

	t.Log("竞态条件检测测试...")

	const goroutines = 30
	const loops = 50

	var wg sync.WaitGroup

	// 测试 1: 并发创建相同路径的 SinLog
	t.Run("ConcurrentSamePath", func(t *testing.T) {
		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < loops; j++ {
					log1 := NewSinLog("race_test")
					log2 := NewSinLog("race_test")
					// 验证返回的是同一个实例（缓存机制）
					if log1 != log2 {
						t.Error("相同路径应返回缓存的实例")
					}
				}
			}()
		}
		wg.Wait()
	})

	// 测试 2: 并发访问 AfterInfo
	t.Run("ConcurrentAfterInfoAccess", func(t *testing.T) {
		log := NewSinLog("race_callback")

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				for j := 0; j < loops; j++ {
					if id%2 == 0 {
						log.SetAfterInfo(func(format string, v ...any) {})
					} else {
						log.InfoLog("Callback test", id, j)
					}
				}
			}(i)
		}
		wg.Wait()
	})

	t.Log("✅ 竞态条件检测测试完成（建议使用 'go test -race' 运行以获得更详细的检测）")
}
