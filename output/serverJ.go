package output

import (
	"encoding/json"
	"fmt"

	http "github.com/898601566/sinCommon/pkg/http"
	log "github.com/898601566/sinCommon/pkg/log"

	"github.com/spf13/viper"
)

// ServerJConfig Server酱 微信通知配置
type ServerJConfig struct {
	URL        string                                       // Server酱 API URL
	Key        string                                       // Server酱密钥
	BeforeSend func(title, content string) (string, string) // 发送前回调
	AfterSend  func()                                       // 发送后回调
}

// ServerJResponse Server酱 API 响应
type ServerJResponse struct {
	Code    int    `json:"code"`
	Message string `json:"msg"`
	Data    any    `json:"data"`
}

// DefaultServerJConfig 默认配置
var DefaultServerJConfig = &ServerJConfig{}

// SendFtqqWechat 发送 Server酱 微信通知
//
// 配置项（config.yaml）：
//
//	serverJ:
//	  url: "https://sctapi.ftqq.com/"
//	  key: "your_key_here"
//
// 参数：
//
//	title: 消息标题
//	content: 消息内容
//
// 返回：
//
//	error: 发送失败时返回错误
//
// 使用示例：
//
//	// 基本使用
//	err := SendFtqqWechat("告警", "服务器 CPU 使用率过高")
//
//	// 使用回调函数
//	DefaultServerJConfig.BeforeSend = func(title, content string) (string, string) {
//	    return "[紧急]" + title, content
//	}
//	err := SendFtqqWechat("测试", "内容")
func SendFtqqWechat(title, content string) error {
	return SendFtqqWechatWithConfig(DefaultServerJConfig, title, content)
}

// SendFtqqWechatWithConfig 使用指定配置发送 Server酱 微信通知
func SendFtqqWechatWithConfig(config *ServerJConfig, title, content string) error {
	// 参数验证
	if err := validateServerJParams(title, content); err != nil {
		return err
	}

	// 获取配置
	url := getServerJURL(config)
	if url == "" {
		return fmt.Errorf("Server酱配置未设置：请检查 serverJ.url 和 serverJ.key")
	}

	// 执行发送前回调
	if config.BeforeSend != nil {
		title, content = config.BeforeSend(title, content)
	}

	// 构建请求数据
	data := map[string]string{
		"title": title,
		"desp":  content,
	}

	// 发送请求
	resp, err := sendServerJRequest(url, data)
	if err != nil || resp == nil {
		return fmt.Errorf("发送 Server酱微信通知失败: %w", err)
	}

	// 执行发送后回调
	if config.AfterSend != nil {
		config.AfterSend()
	}

	log.Print("发送微信通知成功")
	return nil
}

// validateServerJParams 验证 Server酱参数
func validateServerJParams(title, content string) error {
	if len(title) == 0 {
		return fmt.Errorf("消息标题不能为空")
	}
	if len(content) == 0 {
		return fmt.Errorf("消息内容不能为空")
	}
	return nil
}

// getServerJURL 获取 Server酱 API URL
func getServerJURL(config *ServerJConfig) string {
	// 优先使用配置中的 URL
	if config.URL != "" && config.Key != "" {
		return config.URL + config.Key + ".send"
	}

	// 从配置文件读取
	url := viper.GetString("serverJ.url")
	key := viper.GetString("serverJ.key")
	return url + key + ".send"
}

// sendServerJRequest 发送 Server酱请求
func sendServerJRequest(url string, data map[string]string) (*ServerJResponse, error) {
	// 发送 HTTP POST 请求
	respBytes := http.Post(url, data, "application/json")

	// 解析响应
	var resp ServerJResponse
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		log.ErrorLog("解析 Server酱响应失败", string(respBytes))
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	// 检查响应状态
	if resp.Code != 0 {
		log.ErrorLog("发送微信通知失败", fmt.Sprintf("code=%d, msg=%s", resp.Code, resp.Message))
		return &resp, fmt.Errorf("Server酱 API 返回错误: %s", resp.Message)
	}

	return &resp, nil
}
