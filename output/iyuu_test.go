package output

import (
	"testing"

	"github.com/spf13/viper"

	"os")

func init() {
	// 重置 viper 配置
	viper.Reset()
}

// ========== TestSendIyuuWechat 测试主函数 ==========

func TestSendIyuuWechat(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST_CREDENTIALS") == "" {
		t.Skip("Skipping integration test: INTEGRATION_TEST_CREDENTIALS not set")
	}
	// 设置完整的 Iyuu 配置
	viper.Set("iyuu.url", "https://iyuu.cn/")
	viper.Set("iyuu.key", "test_key")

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
			err := SendIyuuWechat(tt.title, tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("SendIyuuWechat() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error() != tt.errMsg {
					t.Errorf("SendIyuuWechat() error = %v, want %v", err, tt.errMsg)
				}
			}
		})
	}
}

// ========== TestSendIyuuWechatWithConfig 测试带配置的发送 ==========

func TestSendIyuuWechatWithConfig(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST_CREDENTIALS") == "" {
		t.Skip("Skipping integration test: INTEGRATION_TEST_CREDENTIALS not set")
	}
	tests := []struct {
		name       string
		config     *IyuuConfig
		title      string
		content    string
		wantErr    bool
		errMsg     string
		skipTest   bool
		skipReason string
	}{
		{
			name: "完整配置",
			config: &IyuuConfig{
				URL: "https://iyuu.cn/",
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
			config:   &IyuuConfig{},
			title:    "测试",
			content:  "内容",
			wantErr:  true,
			errMsg:   "Iyuu 配置未设置",
		},
		{
			name: "空标题",
			config: &IyuuConfig{
				URL: "https://iyuu.cn/",
				Key: "test_key",
			},
			title:    "",
			content:  "内容",
			wantErr:  true,
			errMsg:   "消息标题不能为空",
		},
		{
			name: "空内容",
			config: &IyuuConfig{
				URL: "https://iyuu.cn/",
				Key: "test_key",
			},
			title:    "标题",
			content:  "",
			wantErr:  true,
			errMsg:   "消息内容不能为空",
		},
		{
			name: "只有URL没有Key",
			config: &IyuuConfig{
				URL: "https://iyuu.cn/",
			},
			title:    "标题",
			content:  "内容",
			wantErr:  true,
			errMsg:   "Iyuu 配置未设置",
		},
		{
			name: "只有Key没有URL",
			config: &IyuuConfig{
				Key: "test_key",
			},
			title:    "标题",
			content:  "内容",
			wantErr:  true,
			errMsg:   "Iyuu 配置未设置",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipTest {
				t.Skip(tt.skipReason)
			}

			err := SendIyuuWechatWithConfig(tt.config, tt.title, tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("SendIyuuWechatWithConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error()[:len(tt.errMsg)] != tt.errMsg {
					t.Errorf("SendIyuuWechatWithConfig() error = %v, want包含 %v", err, tt.errMsg)
				}
			}
		})
	}
}

// ========== TestValidateIyuuParams 测试参数验证 ==========

func TestValidateIyuuParams(t *testing.T) {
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
			err := validateIyuuParams(tt.title, tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateIyuuParams() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error() != tt.errMsg {
					t.Errorf("validateIyuuParams() error = %v, want %v", err, tt.errMsg)
				}
			}
		})
	}
}

// ========== TestGetIyuuURL 测试URL获取 ==========

func TestGetIyuuURL(t *testing.T) {
	tests := []struct {
		name       string
		config     *IyuuConfig
		setupViper func()
		expected   string
	}{
		{
			name: "使用配置中的URL和Key",
			config: &IyuuConfig{
				URL: "https://iyuu.cn/",
				Key: "token123",
			},
			expected: "https://iyuu.cn/token123.send",
		},
		{
			name: "配置中有URL，无Key - 使用viper",
			config: &IyuuConfig{
				URL: "https://iyuu.cn/",
			},
			setupViper: func() {
				viper.Set("iyuu.url", "https://iyuu.cn/")
				viper.Set("iyuu.key", "viper_key")
			},
			expected: "https://iyuu.cn/viper_key.send",
		},
		{
			name: "配置中有Key，无URL - 使用viper URL",
			config: &IyuuConfig{
				Key: "config_key",
			},
			setupViper: func() {
				viper.Set("iyuu.url", "https://viper.iyuu.cn/")
				viper.Set("iyuu.key", "viper_key")
			},
			expected: "https://viper.iyuu.cn/config_key.send",
		},
		{
			name: "完全使用viper配置",
			config: &IyuuConfig{},
			setupViper: func() {
				viper.Set("iyuu.url", "https://iyuu.cn/")
				viper.Set("iyuu.key", "viper_key")
			},
			expected: "https://iyuu.cn/viper_key.send",
		},
		{
			name: "配置和viper都为空",
			config: &IyuuConfig{},
			setupViper: func() {
				viper.Reset()
			},
			expected: ".send",
		},
		{
			name: "配置中有完整URL但没有viper",
			config: &IyuuConfig{
				URL: "https://custom.iyuu.cn/",
				Key: "custom_key",
			},
			setupViper: func() {
				viper.Reset()
			},
			expected: "https://custom.iyuu.cn/custom_key.send",
		},
		{
			name: "URL带路径",
			config: &IyuuConfig{
				URL: "https://api.example.com/v1/",
				Key: "testkey",
			},
			expected: "https://api.example.com/v1/testkey.send",
		},
		{
			name: "URL不带尾部斜杠",
			config: &IyuuConfig{
				URL: "https://iyuu.cn",
				Key: "testkey",
			},
			expected: "https://iyuu.cntestkey.send",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			viper.Reset()
			if tt.setupViper != nil {
				tt.setupViper()
			}

			result := getIyuuURL(tt.config)
			if result != tt.expected {
				t.Errorf("getIyuuURL() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// ========== TestSendIyuuRequest 测试请求发送 ==========

func TestSendIyuuRequest(t *testing.T) {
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
			url:  "https://iyuu.cn/test_key.send",
			data: map[string]string{
				"text": "测试标题",
				"desp": "测试内容",
			},
			wantErr:    false,
			skipTest:   true,
			skipReason: "需要实际网络请求",
		},
		{
			name: "空URL",
			url:  "",
			data: map[string]string{
				"text": "测试标题",
				"desp": "测试内容",
			},
			wantErr: true,
		},
		{
			name: "空数据",
			url:  "https://iyuu.cn/test_key.send",
			data: map[string]string{},
			wantErr:    false, // API可能会处理空数据
			skipTest:   true,
			skipReason: "需要实际网络请求",
		},
		{
			name: "包含特殊字符",
			url:  "https://iyuu.cn/test_key.send",
			data: map[string]string{
				"text": "测试@#$%",
				"desp": "内容&*()",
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

			resp, err := sendIyuuRequest(tt.url, tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("sendIyuuRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && resp == nil {
				t.Error("sendIyuuRequest() 返回 nil response")
			}
		})
	}
}

// ========== TestIyuuResponse 测试响应结构 ==========

func TestIyuuResponse(t *testing.T) {
	resp := IyuuResponse{
		ErrCode: 0,
		ErrMsg:  "ok",
		Data:    nil,
	}

	if resp.ErrCode != 0 {
		t.Errorf("ErrCode = %v, want 0", resp.ErrCode)
	}
	if resp.ErrMsg != "ok" {
		t.Errorf("ErrMsg = %v, want 'ok'", resp.ErrMsg)
	}

	// 测试错误响应
	errorResp := IyuuResponse{
		ErrCode: 1,
		ErrMsg:  "error message",
		Data:    nil,
	}

	if errorResp.ErrCode != 1 {
		t.Errorf("ErrCode = %v, want 1", errorResp.ErrCode)
	}
	if errorResp.ErrMsg != "error message" {
		t.Errorf("ErrMsg = %v, want 'error message'", errorResp.ErrMsg)
	}
}

// ========== TestDefaultIyuuConfig 测试默认配置 ==========

func TestDefaultIyuuConfig(t *testing.T) {
	if DefaultIyuuConfig == nil {
		t.Error("DefaultIyuuConfig 应该不为 nil")
	}

	// 测试可以设置属性
	DefaultIyuuConfig.URL = "https://test.com/"
	DefaultIyuuConfig.Key = "test_key"

	if DefaultIyuuConfig.URL != "https://test.com/" {
		t.Errorf("URL = %v, want 'https://test.com/'", DefaultIyuuConfig.URL)
	}
	if DefaultIyuuConfig.Key != "test_key" {
		t.Errorf("Key = %v, want 'test_key'", DefaultIyuuConfig.Key)
	}
}

// ========== TestIyuuCallbacks 测试回调函数 ==========

func TestIyuuCallbacks(t *testing.T) {
	t.Run("BeforeSend回调", func(t *testing.T) {
		beforeCalled := false

		config := &IyuuConfig{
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

		config := &IyuuConfig{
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

		config := &IyuuConfig{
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
		config := &IyuuConfig{}

		// nil 回调不应该panic
		if config.BeforeSend != nil {
			config.BeforeSend("标题", "内容")
		}

		if config.AfterSend != nil {
			config.AfterSend()
		}
	})

	t.Run("BeforeSend修改内容", func(t *testing.T) {
		config := &IyuuConfig{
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

// ========== TestIyuuConfigWithCallbacks 测试配置与回调结合 ==========

func TestIyuuConfigWithCallbacks(t *testing.T) {
	logEntries := []string{}

	config := &IyuuConfig{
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

// ========== TestIyuuConfigWithViper 测试viper配置集成 ==========

func TestIyuuConfigWithViper(t *testing.T) {
	viper.Set("iyuu.url", "https://viper.iyuu.cn/")
	viper.Set("iyuu.key", "viper_key")

	config := &IyuuConfig{}
	url := getIyuuURL(config)

	expected := "https://viper.iyuu.cn/viper_key.send"
	if url != expected {
		t.Errorf("getIyuuURL() = %v, want %v", url, expected)
	}
}

// ========== TestIyuuEdgeCases 测试边界情况 ==========

func TestIyuuEdgeCases(t *testing.T) {
	t.Run("超长标题和内容", func(t *testing.T) {
		longTitle := string(make([]byte, 10000))
		longContent := string(make([]byte, 50000))

		err := validateIyuuParams(longTitle, longContent)
		if err != nil {
			t.Errorf("超长内容应该被接受: %v", err)
		}
	})

	t.Run("Unicode字符", func(t *testing.T) {
		unicodeTitle := "测试🎉🔥💻"
		unicodeContent := "内容😊🚀✨"

		err := validateIyuuParams(unicodeTitle, unicodeContent)
		if err != nil {
			t.Errorf("Unicode字符应该被接受: %v", err)
		}
	})

	t.Run("HTML内容", func(t *testing.T) {
		htmlTitle := "<h1>标题</h1>"
		htmlContent := "<p>内容</p>"

		err := validateIyuuParams(htmlTitle, htmlContent)
		if err != nil {
			t.Errorf("HTML内容应该被接受: %v", err)
		}
	})
}

// ========== 基准测试 ==========

func BenchmarkValidateIyuuParams(b *testing.B) {
	title := "测试标题"
	content := "测试内容"
	for i := 0; i < b.N; i++ {
		_ = validateIyuuParams(title, content)
	}
}

func BenchmarkGetIyuuURL(b *testing.B) {
	viper.Set("iyuu.url", "https://iyuu.cn/")
	viper.Set("iyuu.key", "test_key")

	config := &IyuuConfig{}
	for i := 0; i < b.N; i++ {
		_ = getIyuuURL(config)
	}
}

func BenchmarkIyuuCallbacks(b *testing.B) {
	config := &IyuuConfig{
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
