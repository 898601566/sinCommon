package output

import (
	"encoding/json"
	"fmt"

	"github.com/898601566/sinCommon/sinhttp"
	log "github.com/898601566/sinCommon/log"

	"github.com/spf13/viper"
)

/*
 ============================================================================
 钉钉自定义机器人消息类型扩展
 ============================================================================

 【模块职责】
 支持钉钉自定义机器人的所有消息类型：
  1. text - 文本消息
  2. link - 链接消息
  3. markdown - Markdown消息
  4. actionCard - ActionCard消息（整体跳转、独立跳转）
  5. feedCard - FeedCard消息

 【参考文档】
 https://open.dingtalk.com/document/dingstart/custom-bot-send-message-type

 【设计模式】
  - 策略模式：不同消息类型使用不同的发送策略
  - 建造者模式：复杂消息类型（ActionCard）使用建造者

 【使用示例】
  // 文本消息（原有方式，向后兼容）
  SendDingDing("纯文本消息")

  // Link消息
  SendDingDingLink("链接标题", "链接文本", "https://example.com", "https://pic.url")

  // Markdown消息
  SendDingDingMarkdown("标题", "### Markdown内容\n- 列表项")

  // ActionCard消息
  SendDingDingActionCard("标题", "内容", "按钮名称", "https://jump.url")

  // FeedCard消息
  SendDingDingFeedCard("标题", "链接URL", "图片URL")
 ============================================================================
*/

// DingDingConfig 钉钉通知配置
type DingDingConfig struct {
	URL         string                                       // 钉钉机器人 Webhook URL
	AccessToken string                                       // 访问令牌
	BeforeSend  func(msgType string, data any) (string, any) // 发送前的回调
	AfterSend   func()                                       // 发送后的回调
}

// DingDingResponse 钉钉 API 响应
type DingDingResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// DefaultDingDingConfig 默认配置
var DefaultDingDingConfig = &DingDingConfig{
	// 向后兼容：旧的 BeforeSend 签名
	// 注意：如果设置了新的 BeforeSend，旧的会被覆盖
}

// ============================================================================
// 消息类型结构体
// ============================================================================

// DingDingTextMessage 文本消息
type DingDingTextMessage struct {
	Content string `json:"content"`
}

// DingDingLinkMessage 链接消息
type DingDingLinkMessage struct {
	Title      string `json:"title"`
	Text       string `json:"text"`
	MessageURL string `json:"messageUrl"`
	PicURL     string `json:"picUrl,omitempty"`
}

// DingDingMarkdownMessage Markdown消息
type DingDingMarkdownMessage struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// DingDingActionCardMessage ActionCard消息
type DingDingActionCardMessage struct {
	Title       string          `json:"title"`
	Text        string          `json:"text"`
	Btns        []ActionCardBtn `json:"btns,omitempty"`           // 整体跳转
	Orientation string          `json:"btnOrientation,omitempty"` // 0: 竖直, 1: 横向
	SingleTitle string          `json:"singleTitle,omitempty"`    // 独立跳转
	SingleURL   string          `json:"singleURL,omitempty"`      // 独立跳转
}

// ActionCardBtn ActionCard按钮
type ActionCardBtn struct {
	Title     string `json:"title"`
	ActionURL string `json:"actionURL"`
}

// DingDingFeedCardMessage FeedCard消息
type DingDingFeedCardMessage struct {
	Title      string `json:"title"`
	MessageURL string `json:"messageUrl"`
	PicURL     string `json:"picUrl"`
}

// ============================================================================
// 文本消息（原有接口，向后兼容）
// ============================================================================

// SendDingDing 发送钉钉文本消息通知
//
// 配置项（config.yaml）：
//
//	dingding:
//	  url: "https://oapi.dingtalk.com/robot/send?access_token="
//	  accessToken: "your_token_here"
//
// 参数：
//
//	content: 消息内容
//
// 返回：
//
//	error: 发送失败时返回错误
//
// 使用示例：
//
//	// 基本使用
//	err := SendDingDing("服务器告警：CPU 使用率过高")
//
//	// 使用回调函数
//	DefaultDingDingConfig.BeforeSend = func(content string) string {
//	    return "[告警]" + content
//	}
//	err := SendDingDing("测试消息")
func SendDingDing(content string) error {
	return SendDingDingWithConfig(DefaultDingDingConfig, content)
}

// SendDingDingWithConfig 使用指定配置发送钉钉文本消息
func SendDingDingWithConfig(config *DingDingConfig, content string) error {
	// 构建消息
	msg := DingDingTextMessage{Content: content}
	return sendDingDingMessage(config, "text", msg)
}

// ============================================================================
// Link 消息
// ============================================================================

// SendDingDingLink 发送钉钉Link消息
//
// 参数：
//   - title: 消息标题
//   - text: 消息内容（如果太长只会显示部分）
//   - messageURL: 点击消息跳转的URL
//   - picURL: 图片URL（可选）
//
// 使用示例：
//
//	err := SendDingDingLink(
//	    "五分钟学堂",
//	    "前端技术交流",
//	    "https://www.example.com",
//	    "https://pic.url",
//	)
func SendDingDingLink(title, text, messageURL string, picURL ...string) error {
	return SendDingDingLinkWithConfig(DefaultDingDingConfig, title, text, messageURL, picURL...)
}

// SendDingDingLinkWithConfig 使用指定配置发送Link消息
func SendDingDingLinkWithConfig(config *DingDingConfig, title, text, messageURL string, picURL ...string) error {
	msg := DingDingLinkMessage{
		Title:      title,
		Text:       text,
		MessageURL: messageURL,
	}
	if len(picURL) > 0 && picURL[0] != "" {
		msg.PicURL = picURL[0]
	}
	return sendDingDingMessage(config, "link", msg)
}

// ============================================================================
// Markdown 消息
// ============================================================================

// SendDingDingMarkdown 发送钉钉Markdown消息
//
// 参数：
//   - title: 首屏会话透出的展示内容
//   - text: Markdown格式的消息内容
//
// 使用示例：
//
//	err := SendDingDingMarkdown(
//	    "杭州天气",
//	    "#### 杭州天气 @150xxxxxx14\n" +
//	        "> 9度，西北风1级，空气良89，相对温度73%\n\n" +
//	        "> ![screenshot](https://gw.alipayobjects.com/zos/skylark-tools/public/files/8b11de91e0fe.png)\n" +
//	        "> ###### 10点20分发布 [天气](http://www.thinkpage.cn/)",
//	)
func SendDingDingMarkdown(title, text string) error {
	return SendDingDingMarkdownWithConfig(DefaultDingDingConfig, title, text)
}

// SendDingDingMarkdownWithConfig 使用指定配置发送Markdown消息
func SendDingDingMarkdownWithConfig(config *DingDingConfig, title, text string) error {
	msg := DingDingMarkdownMessage{
		Title: title,
		Text:  text,
	}
	return sendDingDingMessage(config, "markdown", msg)
}

// ============================================================================
// ActionCard 消息
// ============================================================================

// SendDingDingActionCard 发送钉钉ActionCard消息（整体跳转）
//
// 参数：
//   - title: 首屏会话透出的展示内容
//   - text: 消息内容
//   - btnOrientation: 按钮排列方向（0: 竖直, 1: 横向，可选）
//   - btns: 按钮列表（最多3个）
//
// 使用示例：
//
//	err := SendDingDingActionCard(
//	    "乔布斯 20 天前回归苹果",
//	    "![screenshot](https://gw.alipayobjects.com/zos/skylark-tools/public/files/8b11de91e0fe.png) \n"+" ### 20天时间，乔布斯干了什么？\n",
//	    "1",
//	    []output.ActionCardBtn{
//	        {Title: "查看详情", ActionURL: "https://www.example.com"},
//	        {Title: "了解更多", ActionURL: "https://www.example.com"},
//	    },
//	)
func SendDingDingActionCard(title, text string, btns []ActionCardBtn, btnOrientation ...string) error {
	return SendDingDingActionCardWithConfig(DefaultDingDingConfig, title, text, btns, btnOrientation...)
}

// SendDingDingActionCardWithConfig 使用指定配置发送ActionCard消息
func SendDingDingActionCardWithConfig(config *DingDingConfig, title, text string, btns []ActionCardBtn, btnOrientation ...string) error {
	msg := DingDingActionCardMessage{
		Title: title,
		Text:  text,
		Btns:  btns,
	}
	if len(btnOrientation) > 0 {
		msg.Orientation = btnOrientation[0]
	}
	return sendDingDingMessage(config, "actionCard", msg)
}

// SendDingDingActionCardSingle 发送钉钉ActionCard消息（独立跳转）
//
// 参数：
//   - title: 首屏会话透出的展示内容
//   - text: 消息内容
//   - singleTitle: 单个按钮的标题
//   - singleURL: 点击按钮跳转的URL
//   - btnOrientation: 按钮排列方向（可选，默认为0：竖直）
//
// 使用示例：
//
//	err := SendDingDingActionCardSingle(
//	    "建楼机器人优化",
//	    "xxx业务刚上线，用户反馈不是很热烈，希望提高一下曝光度，于是让我们新开发了一款建楼机器人。\n"+"### 20天时间，乔布斯干了什么？\n",
//	    "查看详情",
//	    "https://www.example.com",
//	    "0",
//	)
func SendDingDingActionCardSingle(title, text, singleTitle, singleURL string, btnOrientation ...string) error {
	return SendDingDingActionCardSingleWithConfig(DefaultDingDingConfig, title, text, singleTitle, singleURL, btnOrientation...)
}

// SendDingDingActionCardSingleWithConfig 使用指定配置发送ActionCard消息（独立跳转）
func SendDingDingActionCardSingleWithConfig(config *DingDingConfig, title, text, singleTitle, singleURL string, btnOrientation ...string) error {
	msg := DingDingActionCardMessage{
		Title:       title,
		Text:        text,
		SingleTitle: singleTitle,
		SingleURL:   singleURL,
	}
	if len(btnOrientation) > 0 {
		msg.Orientation = btnOrientation[0]
	}
	return sendDingDingMessage(config, "actionCard", msg)
}

// ============================================================================
// FeedCard 消息
// ============================================================================

// SendDingDingFeedCard 发送钉钉FeedCard消息
//
// 参数：
//   - title: 消息标题
//   - messageURL: 点击消息跳转的URL
//   - picURL: 图片URL
//
// 使用示例：
//
//	err := SendDingDingFeedCard(
//	    "这是 webhook 消息",
//	    "https://open.dingtalk.com/document/dingstart/custom-bot-send-message-type",
//	    "https://gw.alipayobjects.com/zos/skylark-tools/public/files/8b11de91e0fe.png",
//	)
func SendDingDingFeedCard(title, messageURL, picURL string) error {
	return SendDingDingFeedCardWithConfig(DefaultDingDingConfig, title, messageURL, picURL)
}

// SendDingDingFeedCardWithConfig 使用指定配置发送FeedCard消息
func SendDingDingFeedCardWithConfig(config *DingDingConfig, title, messageURL, picURL string) error {
	msg := DingDingFeedCardMessage{
		Title:      title,
		MessageURL: messageURL,
		PicURL:     picURL,
	}
	return sendDingDingMessage(config, "feedCard", msg)
}

// ============================================================================
// 通用发送接口
// ============================================================================

// sendDingDingMessage 发送钉钉消息（通用接口）
func sendDingDingMessage(config *DingDingConfig, msgType string, msg any) error {
	// 执行发送前回调
	if config.BeforeSend != nil {
		_, msg = config.BeforeSend(msgType, msg)
	}

	// 获取配置
	url := getDingDingURL(config)
	if url == "" {
		return fmt.Errorf("钉钉配置未设置：请检查 dingding.url 和 dingding.accessToken")
	}

	// 构建请求数据
	data := map[string]any{
		"msgtype": msgType,
		msgType:   msg,
	}

	// 发送请求
	resp, err := sendDingDingRequest(url, data)
	if err != nil || resp == nil {
		return fmt.Errorf("发送钉钉消息失败: %w", err)
	}

	// 执行发送后回调
	if config.AfterSend != nil {
		config.AfterSend()
	}

	log.Printf("发送钉钉 %s 消息成功", msgType)
	return nil
}

// ============================================================================
// 辅助函数
// ============================================================================

// validateDingDingContent 验证消息内容
func validateDingDingContent(content string) error {
	if len(content) == 0 {
		return fmt.Errorf("消息内容不能为空")
	}
	return nil
}

// getDingDingURL 获取钉钉 API URL
func getDingDingURL(config *DingDingConfig) string {
	// 优先使用配置中的 URL
	if config.URL != "" && config.AccessToken != "" {
		return config.URL + config.AccessToken
	}

	// 从配置文件读取
	url := viper.GetString("dingding.url")
	token := viper.GetString("dingding.accessToken")
	return url + token
}

// sendDingDingRequest 发送钉钉请求
func sendDingDingRequest(url string, data map[string]any) (*DingDingResponse, error) {
	// 注意：不要在这里序列化，sinhttp.Post 会自动序列化
	// 直接传递 map，让 sinhttp.Post 统一处理序列化

	// 发送 HTTP POST 请求（sinhttp.Post 会自动进行 json.Marshal）
	respBytes := sinhttp.Post(url, data, "application/json")

	// 检查响应是否为空（HTTP 请求失败）
	if len(respBytes) == 0 {
		return nil, fmt.Errorf("发送钉钉消息失败: HTTP 请求无响应，请检查网络连接或钉钉 webhook URL 配置")
	}

	// 解析响应
	var resp DingDingResponse
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		log.ErrorLog("解析钉钉响应失败", string(respBytes))
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	// 检查响应状态
	if resp.ErrCode != 0 {
		log.ErrorLog("发送钉钉通知失败", fmt.Sprintf("errcode=%d, errmsg=%s", resp.ErrCode, resp.ErrMsg))
		return &resp, fmt.Errorf("钉钉 API 返回错误: %s", resp.ErrMsg)
	}

	return &resp, nil
}
