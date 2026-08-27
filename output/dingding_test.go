package output

import (
	"testing"

	"github.com/spf13/viper"

	"os"
)

func init() {
	// 重置 viper 配置
	viper.Reset()
}

// ========== TestSendDingDing 测试主函数 ==========

func TestSendDingDing(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST_CREDENTIALS") == "" {
		t.Skip("Skipping integration test: INTEGRATION_TEST_CREDENTIALS not set")
	}
	// 设置测试配置
	viper.Set("dingding.url", "https://oapi.dingtalk.com/robot/send?access_token=")
	viper.Set("dingding.accessToken", "test_token")

	tests := []struct {
		name      string
		content   string
		setupFunc func()
		wantErr   bool
		errMsg    string
	}{
		{
			name:    "正常消息",
			content: "测试消息",
			wantErr: false,
		},
		{
			name:    "空内容应该返回错误",
			content: "",
			wantErr: true,
			errMsg:  "消息内容不能为空",
		},
		{
			name:    "长消息",
			content: string(make([]byte, 1000)),
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setupFunc != nil {
				tt.setupFunc()
			}

			err := SendDingDing(tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("SendDingDing() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error() != tt.errMsg {
					t.Errorf("SendDingDing() error message = %v, want %v", err.Error(), tt.errMsg)
				}
			}
		})
	}
}

// ========== TestSendDingDingWithConfig 测试带配置的发送 ==========

func TestSendDingDingWithConfig(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST_CREDENTIALS") == "" {
		t.Skip("Skipping integration test: INTEGRATION_TEST_CREDENTIALS not set")
	}
	tests := []struct {
		name       string
		config     *DingDingConfig
		content    string
		wantErr    bool
		errMsg     string
		skipTest   bool
		skipReason string
	}{
		{
			name: "使用配置发送",
			config: &DingDingConfig{
				URL:         "https://oapi.dingtalk.com/robot/send?access_token=",
				AccessToken: "test_token",
			},
			content:    "测试消息",
			wantErr:    false,
			skipTest:   true,
			skipReason: "需要实际网络请求",
		},
		{
			name:    "空配置",
			config:  &DingDingConfig{},
			content: "测试消息",
			wantErr: true,
			errMsg:  "钉钉配置未设置",
		},
		{
			name: "空内容",
			config: &DingDingConfig{
				URL:         "https://oapi.dingtalk.com/robot/send?access_token=",
				AccessToken: "test_token",
			},
			content: "",
			wantErr: true,
			errMsg:  "消息内容不能为空",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipTest {
				t.Skip(tt.skipReason)
			}

			err := SendDingDingWithConfig(tt.config, tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("SendDingDingWithConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error() != tt.errMsg && err.Error()[:len(tt.errMsg)] != tt.errMsg {
					t.Errorf("SendDingDingWithConfig() error message = %v, want包含 %v", err.Error(), tt.errMsg)
				}
			}
		})
	}
}

// ========== TestValidateDingDingContent 测试参数验证 ==========

func TestValidateDingDingContent(t *testing.T) {
	tests := []struct {
		name    string
		content string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "正常内容",
			content: "测试消息",
			wantErr: false,
		},
		{
			name:    "空字符串",
			content: "",
			wantErr: true,
			errMsg:  "消息内容不能为空",
		},
		{
			name:    "只有空格",
			content: "   ",
			wantErr: false, // 空格也是有效内容
		},
		{
			name:    "中文字符",
			content: "中文测试消息",
			wantErr: false,
		},
		{
			name:    "特殊字符",
			content: "Test @#$%^&*()",
			wantErr: false,
		},
		{
			name:    "长内容",
			content: string(make([]byte, 10000)),
			wantErr: false,
		},
		{
			name:    "包含换行符",
			content: "第一行\n第二行",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDingDingContent(tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateDingDingContent() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error() != tt.errMsg {
					t.Errorf("validateDingDingContent() error = %v, want %v", err, tt.errMsg)
				}
			}
		})
	}
}

// ========== TestGetDingDingURL 测试URL获取 ==========

func TestGetDingDingURL(t *testing.T) {
	tests := []struct {
		name       string
		config     *DingDingConfig
		setupViper func()
		expected   string
	}{
		{
			name: "使用配置中的URL和Token",
			config: &DingDingConfig{
				URL:         "https://test.com/",
				AccessToken: "token123",
			},
			expected: "https://test.com/token123",
		},
		{
			name: "配置中有URL，无Token - 使用viper",
			config: &DingDingConfig{
				URL: "https://test.com/",
			},
			setupViper: func() {
				viper.Set("dingding.url", "https://test.com/")
				viper.Set("dingding.accessToken", "viper_token")
			},
			expected: "https://test.com/viper_token",
		},
		{
			name: "配置中有Token，无URL - 使用viper URL",
			config: &DingDingConfig{
				AccessToken: "config_token",
			},
			setupViper: func() {
				viper.Set("dingding.url", "https://viper.com/")
				viper.Set("dingding.accessToken", "viper_token")
			},
			expected: "https://viper.com/viper_token",
		},
		{
			name:   "完全使用viper配置",
			config: &DingDingConfig{},
			setupViper: func() {
				viper.Set("dingding.url", "https://oapi.dingtalk.com/robot/send?access_token=")
				viper.Set("dingding.accessToken", "viper_token")
			},
			expected: "https://oapi.dingtalk.com/robot/send?access_token=viper_token",
		},
		{
			name:   "配置和viper都为空",
			config: &DingDingConfig{},
			setupViper: func() {
				viper.Reset()
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			viper.Reset()
			if tt.setupViper != nil {
				tt.setupViper()
			}

			result := getDingDingURL(tt.config)
			if result != tt.expected {
				t.Errorf("getDingDingURL() = %v, want %v", result, tt.expected)
			}
		})
	}
}

// ========== TestSendDingDingRequest 测试请求发送 ==========

func TestSendDingDingRequest(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST_CREDENTIALS") == "" {
		t.Skip("Skipping integration test: INTEGRATION_TEST_CREDENTIALS not set")
	}
	tests := []struct {
		name       string
		url        string
		data       map[string]any
		wantErr    bool
		skipTest   bool
		skipReason string
	}{
		{
			name: "正常请求",
			url:  "https://oapi.dingtalk.com/robot/send?access_token=test",
			data: map[string]any{
				"msgtype": "text",
				"text":    "{\"content\":\"测试\"}",
			},
			wantErr:    false,
			skipTest:   true,
			skipReason: "需要实际网络请求",
		},
		{
			name: "空URL",
			url:  "",
			data: map[string]any{
				"msgtype": "text",
				"text":    "{\"content\":\"测试\"}",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipTest {
				t.Skip(tt.skipReason)
			}

			resp, err := sendDingDingRequest(tt.url, tt.data)
			if (err != nil) != tt.wantErr {
				t.Errorf("sendDingDingRequest() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && resp == nil {
				t.Error("sendDingDingRequest() 返回 nil response")
			}
		})
	}
}

// ========== TestDingDingResponse 测试响应结构 ==========

func TestDingDingResponse(t *testing.T) {
	resp := DingDingResponse{
		ErrCode: 0,
		ErrMsg:  "ok",
	}

	if resp.ErrCode != 0 {
		t.Errorf("ErrCode = %v, want 0", resp.ErrCode)
	}
	if resp.ErrMsg != "ok" {
		t.Errorf("ErrMsg = %v, want 'ok'", resp.ErrMsg)
	}
}

// ========== TestDefaultDingDingConfig 测试默认配置 ==========

func TestDefaultDingDingConfig(t *testing.T) {
	if DefaultDingDingConfig == nil {
		t.Error("DefaultDingDingConfig 应该不为 nil")
	}

	// 测试可以设置属性
	DefaultDingDingConfig.URL = "https://test.com/"
	DefaultDingDingConfig.AccessToken = "test_token"

	if DefaultDingDingConfig.URL != "https://test.com/" {
		t.Errorf("URL = %v, want 'https://test.com/'", DefaultDingDingConfig.URL)
	}
}

// ========== TestDingDingCallbacks 测试回调函数 ==========

func TestDingDingCallbacks(t *testing.T) {
	t.Run("BeforeSend回调", func(t *testing.T) {
		beforeCalled := false

		config := &DingDingConfig{
			BeforeSend: func(msgType string, data any) (string, any) {
				beforeCalled = true
				return msgType, data
			},
		}

		_, result := config.BeforeSend("text", "测试内容")
		if !beforeCalled {
			t.Error("BeforeSend 回调未被调用")
		}
		if result != "测试内容" {
			t.Errorf("BeforeSend = %v, want '测试内容'", result)
		}
	})

	t.Run("AfterSend回调", func(t *testing.T) {
		afterCalled := false

		config := &DingDingConfig{
			AfterSend: func() {
				afterCalled = true
			},
		}

		config.AfterSend()
		if !afterCalled {
			t.Error("AfterSend 回调未被调用")
		}
	})

	t.Run("完整的BeforeSend和AfterSend流程", func(t *testing.T) {
		beforeCalled := false
		afterCalled := false

		config := &DingDingConfig{
			BeforeSend: func(msgType string, data any) (string, any) {
				beforeCalled = true
				return msgType, data
			},
			AfterSend: func() {
				afterCalled = true
			},
		}

		// 测试 BeforeSend
		_, modified := config.BeforeSend("text", "原始内容")
		if !beforeCalled {
			t.Error("BeforeSend 未被调用")
		}
		if modified != "原始内容" {
			t.Errorf("BeforeSend 结果 = %v, want '原始内容'", modified)
		}

		// 测试 AfterSend
		config.AfterSend()
		if !afterCalled {
			t.Error("AfterSend 未被调用")
		}
	})

	t.Run("nil回调", func(t *testing.T) {
		config := &DingDingConfig{}

		// nil 回调不应该panic
		if config.BeforeSend != nil {
			config.BeforeSend("text", "测试")
		}

		if config.AfterSend != nil {
			config.AfterSend()
		}
	})
}

// ========== TestDingDingConfigWithCallbacks 测试配置与回调结合 ==========

func TestDingDingConfigWithCallbacks(t *testing.T) {
	logEntries := []string{}

	config := &DingDingConfig{
		URL:         "https://test.com/",
		AccessToken: "token",
		BeforeSend: func(msgType string, data any) (string, any) {
			logEntries = append(logEntries, "BeforeSend: "+msgType)
			return msgType, data
		},
		AfterSend: func() {
			logEntries = append(logEntries, "AfterSend")
		},
	}

	// 测试 BeforeSend
	_, result := config.BeforeSend("text", "测试消息")
	if result != "测试消息" {
		t.Errorf("BeforeSend = %v, want '测试消息'", result)
	}

	// 测试 AfterSend
	config.AfterSend()

	if len(logEntries) != 2 {
		t.Errorf("日志条目数 = %v, want 2", len(logEntries))
	}
}

// ========== 基准测试 ==========

func BenchmarkValidateDingDingContent(b *testing.B) {
	content := "测试消息内容"
	for i := 0; i < b.N; i++ {
		_ = validateDingDingContent(content)
	}
}

func BenchmarkGetDingDingURL(b *testing.B) {
	viper.Set("dingding.url", "https://oapi.dingtalk.com/robot/send?access_token=")
	viper.Set("dingding.accessToken", "test_token")

	config := &DingDingConfig{}
	for i := 0; i < b.N; i++ {
		_ = getDingDingURL(config)
	}
}

func BenchmarkDingDingCallbacks(b *testing.B) {
	config := &DingDingConfig{
		BeforeSend: func(msgType string, data any) (string, any) {
			return msgType, data
		},
		AfterSend: func() {
			// 空操作
		},
	}

	b.Run("BeforeSend", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = config.BeforeSend("text", "测试内容")
		}
	})

	b.Run("AfterSend", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			config.AfterSend()
		}
	})
}
