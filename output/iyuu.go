package output

import (
	"encoding/json"
	"fmt"

	http "github.com/898601566/sinCommon/pkg/http"
	log "github.com/898601566/sinCommon/pkg/log"

	"github.com/spf13/viper"
)

// IyuuConfig Iyuu 微信通知配置
type IyuuConfig struct {
	URL        string                                       // Iyuu API URL
	Key        string                                       // Iyuu 密钥
	BeforeSend func(title, content string) (string, string) // 发送前回调
	AfterSend  func()                                       // 发送后回调
}

// IyuuResponse Iyuu API 响应
type IyuuResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	Data    any    `json:"data"`
}

// DefaultIyuuConfig 默认配置
var DefaultIyuuConfig = &IyuuConfig{}

// SendIyuuWechat 发送 Iyuu 微信通知
//
// 配置项（config.yaml）：
//
//	iyuu:
//	  url: "https://iyuu.cn/"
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
//	err := SendIyuuWechat("告警", "服务器 CPU 使用率过高")
//
//	// 使用回调函数
//	DefaultIyuuConfig.BeforeSend = func(title, content string) (string, string) {
//	    return "[紧急]" + title, content
//	}
//	err := SendIyuuWechat("测试", "内容")
func SendIyuuWechat(title, content string) error {
	return SendIyuuWechatWithConfig(DefaultIyuuConfig, title, content)
}

// SendIyuuWechatWithConfig 使用指定配置发送 Iyuu 微信通知
func SendIyuuWechatWithConfig(config *IyuuConfig, title, content string) error {
	// 参数验证
	if err := validateIyuuParams(title, content); err != nil {
		return err
	}

	// 获取配置
	url := getIyuuURL(config)
	if url == "" {
		return fmt.Errorf("Iyuu 配置未设置：请检查 iyuu.url 和 iyuu.key")
	}

	// 执行发送前回调
	if config.BeforeSend != nil {
		title, content = config.BeforeSend(title, content)
	}

	// 构建请求数据
	data := map[string]string{
		"text": title,
		"desp": content,
	}

	// 发送请求
	resp, err := sendIyuuRequest(url, data)
	if err != nil || resp == nil {
		return fmt.Errorf("发送 Iyuu 微信通知失败: %w", err)
	}

	// 执行发送后回调
	if config.AfterSend != nil {
		config.AfterSend()
	}

	log.Print("发送微信通知成功")
	return nil
}

// validateIyuuParams 验证 Iyuu 参数
func validateIyuuParams(title, content string) error {
	if len(title) == 0 {
		return fmt.Errorf("消息标题不能为空")
	}
	if len(content) == 0 {
		return fmt.Errorf("消息内容不能为空")
	}
	return nil
}

// getIyuuURL 获取 Iyuu API URL
func getIyuuURL(config *IyuuConfig) string {
	// 优先使用配置中的 URL
	if config.URL != "" && config.Key != "" {
		return config.URL + config.Key + ".send"
	}

	// 从配置文件读取
	url := viper.GetString("iyuu.url")
	key := viper.GetString("iyuu.key")
	return url + key + ".send"
}

// sendIyuuRequest 发送 Iyuu 请求
func sendIyuuRequest(url string, data map[string]string) (*IyuuResponse, error) {
	// 发送 HTTP POST 请求
	respBytes := http.Post(url, data, "application/json")

	// 解析响应
	var resp IyuuResponse
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		log.ErrorLog("解析 Iyuu 响应失败", string(respBytes))
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	// 检查响应状态
	if resp.ErrCode != 0 {
		log.ErrorLog("发送微信通知失败", fmt.Sprintf("errcode=%d, errmsg=%s", resp.ErrCode, resp.ErrMsg))
		return &resp, fmt.Errorf("Iyuu API 返回错误: %s", resp.ErrMsg)
	}

	return &resp, nil
}
