package output

import (
	"fmt"
	"strings"
	"testing"

	"github.com/spf13/viper"

	"os")

func init() {
	// 重置 viper 配置
	viper.Reset()
}

// ========== TestSendEmail 测试主函数 ==========

func TestSendEmail(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST_CREDENTIALS") == "" {
		t.Skip("Skipping integration test: INTEGRATION_TEST_CREDENTIALS not set")
	}
	// 设置完整的邮件配置
	viper.Set("email.from", "sender@example.com")
	viper.Set("email.to", "receiver@example.com")
	viper.Set("email.addr", "smtp.example.com:587")
	viper.Set("email.host", "smtp.example.com")
	viper.Set("email.username", "user@example.com")
	viper.Set("email.password", "password")
	viper.Set("email.identity", "")

	tests := []struct {
		name    string
		title   string
		content string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "正常邮件",
			title:   "测试标题",
			content: "测试内容",
			wantErr: false,
		},
		{
			name:    "空标题",
			title:   "",
			content: "测试内容",
			wantErr: true,
			errMsg:  "邮件标题不能为空",
		},
		{
			name:    "空内容",
			title:   "测试标题",
			content: "",
			wantErr: true,
			errMsg:  "邮件内容不能为空",
		},
		{
			name:    "HTML内容",
			title:   "HTML邮件",
			content: "<h1>标题</h1><p>内容</p>",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SendEmail(tt.title, tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("SendEmail() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error() != tt.errMsg {
					t.Errorf("SendEmail() error = %v, want %v", err, tt.errMsg)
				}
			}
		})
	}
}

// ========== TestSendEmailWithConfig 测试带配置的发送 ==========

func TestSendEmailWithConfig(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST_CREDENTIALS") == "" {
		t.Skip("Skipping integration test: INTEGRATION_TEST_CREDENTIALS not set")
	}
	tests := []struct {
		name    string
		config  *EmailConfig
		title   string
		content string
		wantErr bool
		errMsg  string
	}{
		{
			name: "完整配置",
			config: &EmailConfig{
				From:     "sender@example.com",
				To:       []string{"receiver@example.com"},
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Username: "user",
				Password: "pass",
				Identity: "",
			},
			title:   "测试",
			content: "内容",
			wantErr: false,
		},
		{
			name: "空标题",
			config: &EmailConfig{
				From:     "sender@example.com",
				To:       []string{"receiver@example.com"},
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Username: "user",
				Password: "pass",
			},
			title:   "",
			content: "内容",
			wantErr: true,
			errMsg:  "邮件标题不能为空",
		},
		{
			name: "空内容",
			config: &EmailConfig{
				From:     "sender@example.com",
				To:       []string{"receiver@example.com"},
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Username: "user",
				Password: "pass",
			},
			title:   "标题",
			content: "",
			wantErr: true,
			errMsg:  "邮件内容不能为空",
		},
		{
			name: "缺少From",
			config: &EmailConfig{
				To:       []string{"receiver@example.com"},
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Username: "user",
				Password: "pass",
			},
			title:   "标题",
			content: "内容",
			wantErr: true,
			errMsg:  "发件人地址未配置",
		},
		{
			name: "缺少To",
			config: &EmailConfig{
				From:     "sender@example.com",
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Username: "user",
				Password: "pass",
			},
			title:   "标题",
			content: "内容",
			wantErr: true,
			errMsg:  "收件人地址未配置",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := SendEmailWithConfig(tt.config, tt.title, tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("SendEmailWithConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error()[:len(tt.errMsg)] != tt.errMsg {
					t.Errorf("SendEmailWithConfig() error = %v, want包含 %v", err, tt.errMsg)
				}
			}
		})
	}
}

// ========== TestValidateEmailParams 测试参数验证 ==========

func TestValidateEmailParams(t *testing.T) {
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
			errMsg:  "邮件标题不能为空",
		},
		{
			name:    "空内容",
			title:   "测试标题",
			content: "",
			wantErr: true,
			errMsg:  "邮件内容不能为空",
		},
		{
			name:    "都为空",
			title:   "",
			content: "",
			wantErr: true,
			errMsg:  "邮件标题不能为空",
		},
		{
			name:    "只有空格标题",
			title:   "   ",
			content: "内容",
			wantErr: false,
		},
		{
			name:    "长标题",
			title:   string(make([]byte, 1000)),
			content: "内容",
			wantErr: false,
		},
		{
			name:    "HTML内容",
			title:   "HTML邮件",
			content: "<h1>标题</h1><p>内容</p>",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateEmailParams(tt.title, tt.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateEmailParams() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				if err.Error() != tt.errMsg {
					t.Errorf("validateEmailParams() error = %v, want %v", err, tt.errMsg)
				}
			}
		})
	}
}

// ========== TestValidateEmailConfig 测试配置验证 ==========

func TestValidateEmailConfig(t *testing.T) {
	tests := []struct {
		name    string
		config  *EmailConfig
		wantErr bool
		errMsg  string
	}{
		{
			name: "完整配置",
			config: &EmailConfig{
				From:     "sender@example.com",
				To:       []string{"receiver@example.com"},
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Username: "user",
				Password: "pass",
			},
			wantErr: false,
		},
		{
			name: "多个收件人",
			config: &EmailConfig{
				From:     "sender@example.com",
				To:       []string{"user1@example.com", "user2@example.com"},
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Username: "user",
				Password: "pass",
			},
			wantErr: false,
		},
		{
			name: "缺少From",
			config: &EmailConfig{
				To:       []string{"receiver@example.com"},
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Username: "user",
				Password: "pass",
			},
			wantErr: true,
			errMsg:  "发件人地址未配置",
		},
		{
			name: "缺少To",
			config: &EmailConfig{
				From:     "sender@example.com",
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Username: "user",
				Password: "pass",
			},
			wantErr: true,
			errMsg:  "收件人地址未配置",
		},
		{
			name: "To为空数组",
			config: &EmailConfig{
				From:     "sender@example.com",
				To:       []string{},
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Username: "user",
				Password: "pass",
			},
			wantErr: true,
			errMsg:  "收件人地址未配置",
		},
		{
			name: "缺少Addr",
			config: &EmailConfig{
				From:     "sender@example.com",
				To:       []string{"receiver@example.com"},
				Host:     "smtp.example.com",
				Username: "user",
				Password: "pass",
			},
			wantErr: true,
			errMsg:  "SMTP 服务器地址未配置",
		},
		{
			name: "缺少Host",
			config: &EmailConfig{
				From:     "sender@example.com",
				To:       []string{"receiver@example.com"},
				Addr:     "smtp.example.com:587",
				Username: "user",
				Password: "pass",
			},
			wantErr: true,
			errMsg:  "SMTP 主机未配置",
		},
		{
			name: "缺少Username",
			config: &EmailConfig{
				From:     "sender@example.com",
				To:       []string{"receiver@example.com"},
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Password: "pass",
			},
			wantErr: true,
			errMsg:  "SMTP 用户名未配置",
		},
		{
			name: "缺少Password",
			config: &EmailConfig{
				From:     "sender@example.com",
				To:       []string{"receiver@example.com"},
				Addr:     "smtp.example.com:587",
				Host:     "smtp.example.com",
				Username: "user",
			},
			wantErr: true,
			errMsg:  "SMTP 密码未配置",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateEmailConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateEmailConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" && err != nil {
				// 用 Contains 断言：实现文案附带配置项提示（如"请设置 email.from"），前缀匹配即可
				if !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("validateEmailConfig() error = %v, want包含 %v", err, tt.errMsg)
				}
			}
		})
	}
}

// ========== TestLoadEmailConfig 测试配置加载 ==========

func TestLoadEmailConfig(t *testing.T) {
	// 测试结束后清理全局 viper 状态，避免污染后续测试
	t.Cleanup(func() { viper.Reset() })

	// 设置 viper 配置
	viper.Set("email.from", "config@example.com")
	viper.Set("email.to", "config@example.com")
	viper.Set("email.addr", "smtp.config.com:587")
	viper.Set("email.host", "smtp.config.com")
	viper.Set("email.username", "configuser")
	viper.Set("email.password", "configpass")
	viper.Set("email.identity", "")

	tests := []struct {
		name    string
		config  *EmailConfig
		wantErr bool
		check   func(*EmailConfig) error
	}{
		{
			name:    "使用viper配置",
			config:  &EmailConfig{},
			wantErr: false,
			check: func(cfg *EmailConfig) error {
				if cfg.From != "config@example.com" {
					return fmt.Errorf("From = %v, want 'config@example.com'", cfg.From)
				}
				if len(cfg.To) != 1 || cfg.To[0] != "config@example.com" {
					return fmt.Errorf("To = %v, want ['config@example.com']", cfg.To)
				}
				return nil
			},
		},
		{
			name: "使用传入配置",
			config: &EmailConfig{
				From:     "custom@example.com",
				To:       []string{"custom@example.com"},
				Addr:     "smtp.custom.com:587",
				Host:     "smtp.custom.com",
				Username: "customuser",
				Password: "custompass",
			},
			wantErr: false,
			check: func(cfg *EmailConfig) error {
				if cfg.From != "custom@example.com" {
					return fmt.Errorf("From = %v, want 'custom@example.com'", cfg.From)
				}
				if cfg.Username != "customuser" {
					return fmt.Errorf("Username = %v, want 'customuser'", cfg.Username)
				}
				return nil
			},
		},
		{
			name: "混合配置",
			config: &EmailConfig{
				From: "custom@example.com",
				// 其他从 viper 读取
			},
			wantErr: false,
			check: func(cfg *EmailConfig) error {
				if cfg.From != "custom@example.com" {
					return fmt.Errorf("From = %v, want 'custom@example.com'", cfg.From)
				}
				if cfg.Host != "smtp.config.com" {
					return fmt.Errorf("Host = %v, want 'smtp.config.com'", cfg.Host)
				}
				return nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := loadEmailConfig(tt.config)
			if (err != nil) != tt.wantErr {
				t.Errorf("loadEmailConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && tt.check != nil {
				if err := tt.check(cfg); err != nil {
					t.Error(err)
				}
			}
		})
	}
}

// ========== TestLoadEmailConfigToList 测试toList配置 ==========

func TestLoadEmailConfigToList(t *testing.T) {
	// 重置全局 viper，避免前序测试残留的 email.to 干扰 toList 回退逻辑
	viper.Reset()
	t.Cleanup(func() { viper.Reset() })

	// 测试 toList 配置
	viper.Set("email.from", "sender@example.com")
	viper.Set("email.toList", []string{"user1@example.com", "user2@example.com"})
	viper.Set("email.addr", "smtp.example.com:587")
	viper.Set("email.host", "smtp.example.com")
	viper.Set("email.username", "user")
	viper.Set("email.password", "pass")

	config := &EmailConfig{}
	cfg, err := loadEmailConfig(config)
	if err != nil {
		t.Errorf("loadEmailConfig() error = %v", err)
		return
	}

	if len(cfg.To) != 2 {
		t.Errorf("To length = %v, want 2", len(cfg.To))
	}
}

// ========== TestSendEmailActual 测试实际发送（跳过） ==========

func TestSendEmailActual(t *testing.T) {
	if os.Getenv("INTEGRATION_TEST_CREDENTIALS") == "" {
		t.Skip("Skipping integration test: INTEGRATION_TEST_CREDENTIALS not set")
	}
	t.Skip("需要实际SMTP服务器，跳过测试")

	config := &EmailConfig{
		From:     "test@example.com",
		To:       []string{"test@example.com"},
		Addr:     "smtp.example.com:587",
		Host:     "smtp.example.com",
		Username: "test@example.com",
		Password: "password",
	}

	err := SendEmailWithConfig(config, "测试", "内容")
	if err != nil {
		t.Errorf("SendEmailWithConfig() error = %v", err)
	}
}

// ========== TestEmailCallbacks 测试回调函数 ==========

func TestEmailCallbacks(t *testing.T) {
	t.Run("BeforeSend回调", func(t *testing.T) {
		beforeCalled := false

		config := &EmailConfig{
			BeforeSend: func(title, content string) (string, string) {
				beforeCalled = true
				return "[前缀]" + title, content
			},
		}

		title, content := config.BeforeSend("原始标题", "原始内容")
		if !beforeCalled {
			t.Error("BeforeSend 回调未被调用")
		}
		if title != "[前缀]原始标题" {
			t.Errorf("title = %v, want '[前缀]原始标题'", title)
		}
		if content != "原始内容" {
			t.Errorf("content = %v, want '原始内容'", content)
		}
	})

	t.Run("AfterSend回调", func(t *testing.T) {
		afterCalled := false

		config := &EmailConfig{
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

		config := &EmailConfig{
			BeforeSend: func(title, content string) (string, string) {
				beforeCalled = true
				return "[修改]" + title, "[修改]" + content
			},
			AfterSend: func() {
				afterCalled = true
			},
		}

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

		config.AfterSend()
		if !afterCalled {
			t.Error("AfterSend 未被调用")
		}
	})

	t.Run("nil回调", func(t *testing.T) {
		config := &EmailConfig{}

		if config.BeforeSend != nil {
			config.BeforeSend("标题", "内容")
		}

		if config.AfterSend != nil {
			config.AfterSend()
		}
	})
}

// ========== TestDefaultEmailConfig 测试默认配置 ==========

func TestDefaultEmailConfig(t *testing.T) {
	if DefaultEmailConfig == nil {
		t.Error("DefaultEmailConfig 应该不为 nil")
	}

	// 测试可以设置属性
	DefaultEmailConfig.From = "test@example.com"
	DefaultEmailConfig.To = []string{"receiver@example.com"}

	if DefaultEmailConfig.From != "test@example.com" {
		t.Errorf("From = %v, want 'test@example.com'", DefaultEmailConfig.From)
	}
}

// ========== TestEmailConfigWithMultipleRecipients 测试多收件人 ==========

func TestEmailConfigWithMultipleRecipients(t *testing.T) {
	config := &EmailConfig{
		From:     "sender@example.com",
		To:       []string{"user1@example.com", "user2@example.com", "user3@example.com"},
		Addr:     "smtp.example.com:587",
		Host:     "smtp.example.com",
		Username: "user",
		Password: "pass",
	}

	err := validateEmailConfig(config)
	if err != nil {
		t.Errorf("validateEmailConfig() error = %v", err)
	}

	if len(config.To) != 3 {
		t.Errorf("To length = %v, want 3", len(config.To))
	}
}

// ========== 基准测试 ==========

func BenchmarkValidateEmailParams(b *testing.B) {
	title := "测试标题"
	content := "测试内容"
	for i := 0; i < b.N; i++ {
		_ = validateEmailParams(title, content)
	}
}

func BenchmarkValidateEmailConfig(b *testing.B) {
	config := &EmailConfig{
		From:     "sender@example.com",
		To:       []string{"receiver@example.com"},
		Addr:     "smtp.example.com:587",
		Host:     "smtp.example.com",
		Username: "user",
		Password: "pass",
	}
	for i := 0; i < b.N; i++ {
		_ = validateEmailConfig(config)
	}
}

func BenchmarkEmailCallbacks(b *testing.B) {
	config := &EmailConfig{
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
