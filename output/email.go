package output

import (
	"fmt"
	"net/smtp"
	"strings"

	log "github.com/898601566/sinCommon/pkg/log"

	"github.com/jordan-wright/email"
	"github.com/spf13/viper"
)

// EmailConfig 邮件配置
type EmailConfig struct {
	From       string                                                    // 发件人邮箱
	To         []string                                                  // 收件人邮箱列表
	Addr       string                                                    // SMTP 服务器地址（格式：host:port）
	Host       string                                                    // SMTP 主机
	Username   string                                                    // SMTP 用户名
	Password   string                                                    // SMTP 密码
	Identity   string                                                    // SMTP 身份（通常为空）
	BeforeSend func(title, content string) (newTitle, newContent string) // 发送前回调
	AfterSend  func()                                                    // 发送后回调
}

// DefaultEmailConfig 默认配置
var DefaultEmailConfig = &EmailConfig{}

// SendEmail 发送邮件
//
// 配置项（config.yaml）：
//
//	email:
//	  from: "sender@example.com"
//	  to: "receiver@example.com"
//	  toList:
//	    - "receiver1@example.com"
//	    - "receiver2@example.com"
//	  addr: "smtp.example.com:587"
//	  host: "smtp.example.com"
//	  username: "user@example.com"
//	  password: "password"
//	  identity: ""
//
// 参数：
//
//	title: 邮件标题
//	content: 邮件内容（支持 HTML）
//
// 返回：
//
//	error: 发送失败时返回错误
//
// 使用示例：
//
//	// 基本使用
//	err := SendEmail("测试邮件", "<h1>这是测试内容</h1>")
//
//	// 发送给多个收件人
//	DefaultEmailConfig.To = []string{"user1@example.com", "user2@example.com"}
//	err := SendEmail("群发邮件", "内容")
//
//	// 使用回调函数
//	DefaultEmailConfig.BeforeSend = func(title, content string) (string, string) {
//	    return "[前缀]" + title, content
//	}
func SendEmail(title, content string) error {
	return SendEmailWithConfig(DefaultEmailConfig, title, content)
}

// SendEmailWithConfig 使用指定配置发送邮件
func SendEmailWithConfig(config *EmailConfig, title, content string) error {
	// 参数验证
	if err := validateEmailParams(title, content); err != nil {
		return err
	}

	// 执行发送前回调（在验证配置之前，确保回调始终被调用）
	if config.BeforeSend != nil {
		title, content = config.BeforeSend(title, content)
	}

	// 加载配置
	cfg, err := loadEmailConfig(config)
	if err != nil {
		return err
	}

	// 创建邮件对象
	em := email.NewEmail()
	em.From = cfg.From
	em.To = cfg.To
	em.Subject = title
	em.HTML = []byte(content)

	// 发送邮件
	if err := sendEmail(em, cfg); err != nil {
		return fmt.Errorf("发送邮件失败: %w", err)
	}

	// 执行发送后回调
	if config.AfterSend != nil {
		config.AfterSend()
	}

	log.Printf("发送邮件成功: %s", title)
	return nil
}

// validateEmailParams 验证邮件参数
func validateEmailParams(title, content string) error {
	if len(title) == 0 {
		return fmt.Errorf("邮件标题不能为空")
	}
	if len(content) == 0 {
		return fmt.Errorf("邮件内容不能为空")
	}
	return nil
}

// loadEmailConfig 加载邮件配置
func loadEmailConfig(config *EmailConfig) (*EmailConfig, error) {
	cfg := &EmailConfig{}

	// 如果配置中有值，使用配置的值
	if config.From != "" {
		cfg.From = config.From
	} else {
		cfg.From = viper.GetString("email.from")
	}

	if len(config.To) > 0 {
		cfg.To = config.To
	} else {
		// 优先使用单个 to 配置
		emailTo := viper.GetString("email.to")
		if emailTo != "" {
			cfg.To = []string{emailTo}
		} else {
			// 使用 toList 配置
			cfg.To = viper.GetStringSlice("email.toList")
		}
	}

	if config.Addr != "" {
		cfg.Addr = config.Addr
	} else {
		cfg.Addr = viper.GetString("email.addr")
	}

	if config.Host != "" {
		cfg.Host = config.Host
	} else {
		cfg.Host = viper.GetString("email.host")
	}

	if config.Username != "" {
		cfg.Username = config.Username
	} else {
		cfg.Username = viper.GetString("email.username")
	}

	if config.Password != "" {
		cfg.Password = config.Password
	} else {
		cfg.Password = viper.GetString("email.password")
	}

	if config.Identity != "" {
		cfg.Identity = config.Identity
	} else {
		cfg.Identity = viper.GetString("email.identity")
	}

	// 验证必需配置
	if err := validateEmailConfig(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// validateEmailConfig 验证邮件配置
func validateEmailConfig(cfg *EmailConfig) error {
	if cfg.From == "" {
		return fmt.Errorf("发件人地址未配置：请设置 email.from")
	}
	if len(cfg.To) == 0 {
		return fmt.Errorf("收件人地址未配置：请设置 email.to 或 email.toList")
	}
	if cfg.Addr == "" {
		return fmt.Errorf("SMTP 服务器地址未配置：请设置 email.addr")
	}
	if cfg.Host == "" {
		return fmt.Errorf("SMTP 主机未配置：请设置 email.host")
	}
	if cfg.Username == "" {
		return fmt.Errorf("SMTP 用户名未配置：请设置 email.username")
	}
	if cfg.Password == "" {
		return fmt.Errorf("SMTP 密码未配置：请设置 email.password")
	}
	return nil
}

// sendEmail 发送邮件
func sendEmail(em *email.Email, cfg *EmailConfig) error {
	auth := smtp.PlainAuth(
		cfg.Identity,
		cfg.Username,
		cfg.Password,
		cfg.Host,
	)

	err := em.Send(cfg.Addr, auth)
	if err != nil {
		// 过滤掉 "short response" 错误（这是正常的 SMTP 行为）
		if !strings.HasPrefix(err.Error(), "short") {
			return err
		}
	}

	return nil
}
