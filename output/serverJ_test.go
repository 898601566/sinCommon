package output

import (
	"testing"

	"github.com/spf13/viper"

	"os")

func init() {
	// 重置 viper 配置
	viper.Reset()
}

// ========== TestSendFtqqWechat 测试主函数 ==========

func TestSendFtqqWechat(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST_CREDENTIALS") == "" {
		t.Skip("Skipping integration test: INTEGRATION_TEST_CREDENTIALS not set")
	}
	// 设置完整的 ServerJ 配置
	viper.Set("serverJ.url", "https://sctapi.ftqq.com/")
	viper.Set("serverJ.key", "test_key")

	tests := []struct {
		name    string
		title   string
		content string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "正常消息",
			title:   "测试标题",
			content: "测试内容",
			wantErr: false,
		},
		{
			name:    "空标题",
			title:   "",
			content: "测试内容",
			wantErr: true,
			errMsg:  "消息标题不能为空",
		},
		{
			name:    "空内容",
			title:   "测试标题",
			content: "",
			wantErr: true,
			errMsg:  "消息内容不能为空",
		},
		{
			name:    "都为空",
			title:   "",
			content: "",
			wantErr: true,
			errMsg:  "消息标题不能为空",
		},
		{
			name:    "长标题",
			title:   string(make([]byte, 1000)),
			content: "测试内容",
			wantErr: false,
		},
		{
			name:    "长内容",
			title:   "测试标题",
			content: string(make([]byte, 10000)),
			wantErr: false,
		},
		{
			name:    "包含特殊字符",
			title:   "测试@#$%",
			content: "内容&*()",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SendFtqqWechat(tt.title, tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("SendFtqqWechat() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error() != tt.errMsg {
					t.Errorf("SendFtqqWechat() error = %v, want %v", err, tt.errMsg)
				}
			}
		})
	}
}

// ========== TestSendFtqqWechatWithConfig 测试带配置的发送 ==========

func TestSendFtqqWechatWithConfig(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST_CREDENTIALS") == "" {
		t.Skip("Skipping integration test: INTEGRATION_TEST_CREDENTIALS not set")
	}
	tests := []struct {
		name       string
		config     *ServerJConfig
		title      string
		content    string
		wantErr    bool
		errMsg     string
		skipTest   bool
		skipReason string
	}{
		{
			name: "完整配置",
			config: &ServerJConfig{
				URL: "https://sctapi.ftqq.com/",
				Key: "test_key",
			},
			title:      "测试",
			content:    "内容",
			wantErr:    false,
			skipTest:   true,
			skipReason: "需要实际网络请求",
		},
		{
			name:     "空配置",
			config:   &ServerJConfig{},
			title:    "测试",
			content:  "内容",
			wantErr:  true,
			errMsg:   "Server酱配置未设置",
		},
		{
			name: "空标题",
			config: &ServerJConfig{
				URL: "https://sctapi.ftqq.com/",
				Key: "test_key",
			},
			title:    "",
			content:  "内容",
			wantErr:  true,
			errMsg:   "消息标题不能为空",
		},
		{
			name: "空内容",
			config: &ServerJConfig{
				URL: "https://sctapi.ftqq.com/",
				Key: "test_key",
			},
			title:    "标题",
			content:  "",
			wantErr:  true,
			errMsg:   "消息内容不能为空",
		},
		{
			name: "只有URL没有Key",
			config: &ServerJConfig{
				URL: "https://sctapi.ftqq.com/",
			},
			title:    "标题",
			content:  "内容",
			wantErr:  true,
			errMsg:   "Server酱配置未设置",
		},
		{
			name: "只有Key没有URL",
			config: &ServerJConfig{
				Key: "test_key",
			},
			title:    "标题",
			content:  "内容",
			wantErr:  true,
			errMsg:   "Server酱配置未设置",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipTest {
				t.Skip(tt.skipReason)
			}

			err := SendFtqqWechatWithConfig(tt.config, tt.title, tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("SendFtqqWechatWithConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error()[:len(tt.errMsg)] != tt.errMsg {
					t.Errorf("SendFtqqWechatWithConfig() error = %v, want包含 %v", err, tt.errMsg)
				}
			}
		})
	}
}

// ========== TestValidateServerJParams 测试参数验证 ==========

func TestValidateServerJParams(t *testing.T) {
	tests := []struct {
		name    string
		title   string
		content string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "正常参数",
			title:   "测试标题",
			content: "测试内容",
			wantErr: false,
		},
		{
			name:    "空标题",
			title:   "",
			content: "测试内容",
			wantErr: true,
			errMsg:  "消息标题不能为空",
		},
		{
			name:    "空内容",
			title:   "测试标题",
			content: "",
			wantErr: true,
			errMsg:  "消息内容不能为空",
		},
		{
			name:    "都为空",
			title:   "",
			content: "",
			wantErr: true,
			errMsg:  "消息标题不能为空",
		},
		{
			name:    "只有空格标题",
			title:   "   ",
			content: "内容",
			wantErr: false, // 空格也是有效内容
		},
		{
			name:    "只有空格内容",
			title:   "标题",
			content: "   ",
			wantErr: false, // 空格也是有效内容
		},
		{
			name:    "长标题",
			title:   string(make([]byte, 1000)),
			content: "内容",
			wantErr: false,
		},
		{
			name:    "长内容",
			title:   "标题",
			content: string(make([]byte, 10000)),
			wantErr: false,
		},
		{
			name:    "包含换行符",
			title:   "标题\n第二行",
			content: "内容",
			wantErr: false,
		},
		{
			name:    "包含特殊字符",
			title:   "测试@#$%^&*()",
			content: "内容{}|:<>?/~`",
			wantErr: false,
		},
		{
			name:    "中文字符",
			title:   "中文标题测试",
			content: "中文内容测试",
			wantErr: false,
		},
		{
			name:    "混合语言",
			title:   "Test测试123",
			content: "内容Content",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateServerJParams(tt.title, tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateServerJParams() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error() != tt.errMsg {
					t.Errorf("validateServerJParams() error = %v, want %v", err, tt.errMsg)
				}
			}
		})
	}
}

// ========== TestGetServerJURL 测试URL获取 ==========

func TestGetServerJURL(t *testing.T) {
	tests := []struct {
		name       string
		config     *ServerJConfig
		setupViper func()
		expected   string
	}{
		{
			name: "使用配置中的URL和Key",
			config: &ServerJConfig{
				URL: "https://sctapi.ftqq.com/",
				Key: "token123",
			},
			expected: "https://sctapi.ftqq.com/token123.send",
		},
		{
			name: "配置中有URL，无Key - 使用viper",
			config: &ServerJConfig{
				URL: "https://sctapi.ftqq.com/",
			},
			setupViper: func() {
				viper.Set("serverJ.url", "https://sctapi.ftqq.com/")
				viper.Set("serverJ.key", "viper_key")
			},
			expected: "https://sctapi.ftqq.com/viper_key.send",
		},
		{
			name: "配置中有Key，无URL - 使用viper URL",
			config: &ServerJConfig{
				Key: "config_key",
			},
			setupViper: func() {
				viper.Set("serverJ.url", "https://viper.ftqq.com/")
				viper.Set("serverJ.key", "viper_key")
			},
			expected: "https://viper.ftqq.com/viper_key.send",
		},
		{
			name: "完全使用viper配置",
			config: &ServerJConfig{},
			setupViper: func() {
				viper.Set("serverJ.url", "https://sctapi.ftqq.com/")
				viper.Set("serverJ.key", "viper_key")
			},
			expected: "https://sctapi.ftqq.com/viper_key.send",
		},
		{
			name: "配置和viper都为空",
			config: &ServerJConfig{},
			setupViper: func() {
				viper.Reset()
			},
			expected: ".send",
		},
		{
			name: "配置中有完整URL但没有viper",
			config: &ServerJConfig{
				URL: "https://custom.ftqq.com/",
				Key: "custom_key",
			},
			setupViper: func() {
				viper.Reset()
			},
			expected: "https://custom.ftqq.com/custom_key.send",
		},
		{
			name: "URL带路径",
			config: &ServerJConfig{
				URL: "https://api.example.com/v1/",
				Key: "testkey",
			},
			expected: "https://api.example.com/v1/testkey.send",
		},
		{
			name: "URL不带尾部斜杠",
			config: &ServerJConfig{
				URL: "https://sctapi.ftqq.com",
				Key: "testkey",
			},
			expected: "https://sctapi.ftqq.comtestkey.send",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			viper.Reset()
			if tt.setupViper != nil {
				tt.setupViper()
			}

			result := getServerJURL(tt.config)
			if result != tt.expected {
				t.Errorf("getServerJURL() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// ========== TestSendServerJRequest 测试请求发送 ==========

func TestSendServerJRequest(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST_CREDENTIALS") == "" {
		t.Skip("Skipping integration test: INTEGRATION_TEST_CREDENTIALS not set")
	}
	tests := []struct {
		name       string
		url        string
		data       map[string]string
		wantErr    bool
		skipTest   bool
		skipReason string
	}{
		{
			name: "正常请求",
			url:  "https://sctapi.ftqq.com/test_key.send",
			data: map[string]string{
				"title": "测试标题",
				"desp":  "测试内容",
			},
			wantErr:    false,
			skipTest:   true,
			skipReason: "需要实际网络请求",
		},
		{
			name: "空URL",
			url:  "",
			data: map[string]string{
				"title": "测试标题",
				"desp":  "测试内容",
			},
			wantErr: true,
		},
		{
			name: "空数据",
			url:  "https://sctapi.ftqq.com/test_key.send",
			data: map[string]string{},
			wantErr:    false, // API可能会处理空数据
			skipTest:   true,
			skipReason: "需要实际网络请求",
		},
		{
			name: "包含特殊字符",
			url:  "https://sctapi.ftqq.com/test_key.send",
			data: map[string]string{
				"title": "测试@#$%",
				"desp":  "内容&*()",
			},
			wantErr:    false,
			skipTest:   true,
			skipReason: "需要实际网络请求",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipTest {
				t.Skip(tt.skipReason)
			}

			resp, err := sendServerJRequest(tt.url, tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("sendServerJRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && resp == nil {
				t.Error("sendServerJRequest() 返回 nil response")
			}
		})
	}
}

// ========== TestServerJResponse 测试响应结构 ==========

func TestServerJResponse(t *testing.T) {
	resp := ServerJResponse{
		Code:    0,
		Message: "ok",
		Data:    nil,
	}

	if resp.Code != 0 {
		t.Errorf("Code = %v, want 0", resp.Code)
	}
	if resp.Message != "ok" {
		t.Errorf("Message = %v, want 'ok'", resp.Message)
	}

	// 测试错误响应
	errorResp := ServerJResponse{
		Code:    1,
		Message: "error message",
		Data:    nil,
	}

	if errorResp.Code != 1 {
		t.Errorf("Code = %v, want 1", errorResp.Code)
	}
	if errorResp.Message != "error message" {
		t.Errorf("Message = %v, want 'error message'", errorResp.Message)
	}
}

// ========== TestDefaultServerJConfig 测试默认配置 ==========

func TestDefaultServerJConfig(t *testing.T) {
	if DefaultServerJConfig == nil {
		t.Error("DefaultServerJConfig 应该不为 nil")
	}

	// 测试可以设置属性
	DefaultServerJConfig.URL = "https://test.com/"
	DefaultServerJConfig.Key = "test_key"

	if DefaultServerJConfig.URL != "https://test.com/" {
		t.Errorf("URL = %v, want 'https://test.com/'", DefaultServerJConfig.URL)
	}
	if DefaultServerJConfig.Key != "test_key" {
		t.Errorf("Key = %v, want 'test_key'", DefaultServerJConfig.Key)
	}
}

// ========== TestServerJCallbacks 测试回调函数 ==========

func TestServerJCallbacks(t *testing.T) {
	t.Run("BeforeSend回调", func(t *testing.T) {
		beforeCalled := false

		config := &ServerJConfig{
			BeforeSend: func(title, content string) (string, string) {
				beforeCalled = true
				return "[前缀]" + title, "[修改]" + content
			},
		}

		title, content := config.BeforeSend("原始标题", "原始内容")
		if !beforeCalled {
			t.Error("BeforeSend 回调未被调用")
		}
		if title != "[前缀]原始标题" {
			t.Errorf("title = %v, want '[前缀]原始标题'", title)
		}
		if content != "[修改]原始内容" {
			t.Errorf("content = %v, want '[修改]原始内容'", content)
		}
	})

	t.Run("AfterSend回调", func(t *testing.T) {
		afterCalled := false

		config := &ServerJConfig{
			AfterSend: func() {
				afterCalled = true
			},
		}

		config.AfterSend()
		if !afterCalled {
			t.Error("AfterSend 回调未被调用")
		}
	})

	t.Run("完整的回调流程", func(t *testing.T) {
		beforeCalled := false
		afterCalled := false

		config := &ServerJConfig{
			BeforeSend: func(title, content string) (string, string) {
				beforeCalled = true
				return "[修改]" + title, "[修改]" + content
			},
			AfterSend: func() {
				afterCalled = true
			},
		}

		// 测试 BeforeSend
		title, content := config.BeforeSend("标题", "内容")
		if !beforeCalled {
			t.Error("BeforeSend 未被调用")
		}
		if title != "[修改]标题" {
			t.Errorf("title = %v, want '[修改]标题'", title)
		}
		if content != "[修改]内容" {
			t.Errorf("content = %v, want '[修改]内容'", content)
		}

		// 测试 AfterSend
		config.AfterSend()
		if !afterCalled {
			t.Error("AfterSend 未被调用")
		}
	})

	t.Run("nil回调", func(t *testing.T) {
		config := &ServerJConfig{}

		// nil 回调不应该panic
		if config.BeforeSend != nil {
			config.BeforeSend("标题", "内容")
		}

		if config.AfterSend != nil {
			config.AfterSend()
		}
	})

	t.Run("BeforeSend修改内容", func(t *testing.T) {
		config := &ServerJConfig{
			BeforeSend: func(title, content string) (string, string) {
				// 添加时间戳
				return "[" + title + "] 时间戳", content + "\n发送时间: 2024-01-01"
			},
		}

		title, content := config.BeforeSend("告警", "服务器异常")
		if title != "[告警] 时间戳" {
			t.Errorf("title = %v, want '[告警] 时间戳'", title)
		}
		if content != "服务器异常\n发送时间: 2024-01-01" {
			t.Errorf("content = %v, want '服务器异常\\n发送时间: 2024-01-01'", content)
		}
	})
}

// ========== TestServerJConfigWithCallbacks 测试配置与回调结合 ==========

func TestServerJConfigWithCallbacks(t *testing.T) {
	logEntries := []string{}

	config := &ServerJConfig{
		URL: "https://test.com/",
		Key: "token",
		BeforeSend: func(title, content string) (string, string) {
			logEntries = append(logEntries, "BeforeSend: "+title)
			return "[LOG] " + title, content
		},
		AfterSend: func() {
			logEntries = append(logEntries, "AfterSend")
		},
	}

	// 测试 BeforeSend
	title, content := config.BeforeSend("测试消息", "测试内容")
	if title != "[LOG] 测试消息" {
		t.Errorf("BeforeSend title = %v, want '[LOG] 测试消息'", title)
	}
	if content != "测试内容" {
		t.Errorf("BeforeSend content = %v, want '测试内容'", content)
	}

	// 测试 AfterSend
	config.AfterSend()

	if len(logEntries) != 2 {
		t.Errorf("日志条目数 = %v, want 2", len(logEntries))
	}
	if logEntries[0] != "BeforeSend: 测试消息" {
		t.Errorf("第一条日志 = %v, want 'BeforeSend: 测试消息'", logEntries[0])
	}
	if logEntries[1] != "AfterSend" {
		t.Errorf("第二条日志 = %v, want 'AfterSend'", logEntries[1])
	}
}

// ========== TestServerJConfigWithViper 测试viper配置集成 ==========

func TestServerJConfigWithViper(t *testing.T) {
	viper.Set("serverJ.url", "https://viper.ftqq.com/")
	viper.Set("serverJ.key", "viper_key")

	config := &ServerJConfig{}
	url := getServerJURL(config)

	expected := "https://viper.ftqq.com/viper_key.send"
	if url != expected {
		t.Errorf("getServerJURL() = %v, want %v", url, expected)
	}
}

// ========== TestServerJEdgeCases 测试边界情况 ==========

func TestServerJEdgeCases(t *testing.T) {
	t.Run("超长标题和内容", func(t *testing.T) {
		longTitle := string(make([]byte, 10000))
		longContent := string(make([]byte, 50000))

		err := validateServerJParams(longTitle, longContent)
		if err != nil {
			t.Errorf("超长内容应该被接受: %v", err)
		}
	})

	t.Run("Unicode字符", func(t *testing.T) {
		unicodeTitle := "测试🎉🔥💻"
		unicodeContent := "内容😊🚀✨"

		err := validateServerJParams(unicodeTitle, unicodeContent)
		if err != nil {
			t.Errorf("Unicode字符应该被接受: %v", err)
		}
	})

	t.Run("HTML内容", func(t *testing.T) {
		htmlTitle := "<h1>标题</h1>"
		htmlContent := "<p>内容</p>"

		err := validateServerJParams(htmlTitle, htmlContent)
		if err != nil {
			t.Errorf("HTML内容应该被接受: %v", err)
		}
	})
}

// ========== 基准测试 ==========

func BenchmarkValidateServerJParams(b *testing.B) {
	title := "测试标题"
	content := "测试内容"
	for i := 0; i < b.N; i++ {
		_ = validateServerJParams(title, content)
	}
}

func BenchmarkGetServerJURL(b *testing.B) {
	viper.Set("serverJ.url", "https://sctapi.ftqq.com/")
	viper.Set("serverJ.key", "test_key")

	config := &ServerJConfig{}
	for i := 0; i < b.N; i++ {
		_ = getServerJURL(config)
	}
}

func BenchmarkServerJCallbacks(b *testing.B) {
	config := &ServerJConfig{
		BeforeSend: func(title, content string) (string, string) {
			return "[前缀]" + title, content
		},
		AfterSend: func() {
			// 空操作
		},
	}

	b.Run("BeforeSend", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = config.BeforeSend("测试标题", "测试内容")
		}
	})

	b.Run("AfterSend", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			config.AfterSend()
		}
	})
}
