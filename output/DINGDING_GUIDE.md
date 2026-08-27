# 钉钉消息类型扩展使用指南

## 概述

已扩展 `sin/common/output/dingding.go`，支持钉钉自定义机器人的所有 5 种消息类型：
- ✅ text - 文本消息
- ✅ link - 链接消息
- ✅ markdown - Markdown消息
- ✅ actionCard - ActionCard消息（整体跳转、独立跳转）
- ✅ feedCard - FeedCard消息

## API 参考

### 1. 文本消息（原有接口，向后兼容）

```go
// 基本使用
err := output.SendDingDing("服务器告警：CPU 使用率过高")

// 使用配置
config := &output.DingDingConfig{
    URL:         "https://oapi.dingtalk.com/robot/send?access_token=",
    AccessToken: "your_token",
}
err := output.SendDingDingWithConfig(config, "测试消息")
```

### 2. Link 消息

```go
err := output.SendDingDingLink(
    "五分钟学堂",                        // title: 消息标题
    "前端技术交流，每周更新",              // text: 消息内容
    "https://www.example.com/article", // messageURL: 点击跳转的URL
    "https://pic.url/image.jpg",       // picURL: 图片URL（可选）
)
```

**参数说明：**
- `title`: 消息标题（首屏会话透出）
- `text`: 消息内容（太长只会显示部分）
- `messageURL`: 点击消息跳转的URL
- `picURL`: 图片URL（可选）

### 3. Markdown 消息

```go
content := "#### 杭州天气 @150xxxxxx14\n" +
    "> 9度，西北风1级，空气良89，相对温度73%\n\n" +
    "> ![screenshot](https://gw.alipayobjects.com/zos/skylark-tools/public/files/8b11de91e0fe.png)\n" +
    "> ###### 10点20分发布 [天气](http://www.thinkpage.cn/)\n"

err := output.SendDingDingMarkdown("杭州天气", content)
```

**支持的 Markdown 语法：**
- 标题：`#` `##` `###` `####` `#####` `######`
- 引用：`>`
- 图片：`![alt](url)`
- 链接：`[text](url)`
- 加粗：`**text**`
- 列表：`-` 或 `1.` `2.`
- 代码：` `code` ```

### 4. ActionCard 消息

#### 4.1 整体跳转（多个按钮）

```go
btns := []output.ActionCardBtn{
    {Title: "查看详情", ActionURL: "https://www.example.com/details"},
    {Title: "了解更多", ActionURL: "https://www.example.com/learn"},
    {Title: "立即购买", ActionURL: "https://www.example.com/buy"},
}

err := output.SendDingDingActionCard(
    "乔布斯 20 天前回归苹果",  // title
    "![screenshot](https://gw.alipayobjects.com/zos/skylark-tools/public/files/8b11de91e0fe.png)\n" +
        "### 20天时间，乔布斯干了什么？\n",  // text
    btns,         // btns: 按钮列表（最多3个）
    "1",          // btnOrientation: 0-竖直, 1-横向（可选）
)
```

#### 4.2 独立跳转（单个按钮）

```go
err := output.SendDingDingActionCardSingle(
    "建楼机器人优化",  // title
    "xxx业务刚上线，用户反馈不是很热烈，希望提高一下曝光度。\n" +
        "### 20天时间，乔布斯干了什么？\n",  // text
    "查看详情",         // singleTitle: 按钮标题
    "https://www.example.com",  // singleURL: 跳转URL
    "0",                // btnOrientation: 0-竖直, 1-横向（可选）
)
```

**参数说明：**
- `title`: 首屏会话透出的展示内容
- `text`: 消息内容（支持 Markdown）
- `btnOrientation`: 按钮排列方向（0: 竖直, 1: 横向，默认 0）
- `btns`: 按钮列表（整体跳转，最多3个）
- `singleTitle`: 单个按钮标题（独立跳转）
- `singleURL`: 单个按钮跳转URL（独立跳转）

### 5. FeedCard 消息

```go
err := output.SendDingDingFeedCard(
    "这是 webhook 消息",  // title: 消息标题
    "https://open.dingtalk.com/document/dingstart/custom-bot-send-message-type",  // messageURL: 点击跳转的URL
    "https://gw.alipayobjects.com/zos/skylark-tools/public/files/8b11de91e0fe.png",  // picURL: 图片URL
)
```

**参数说明：**
- `title`: 消息标题
- `messageURL`: 点击消息跳转的URL
- `picURL`: 图片URL

## 在 sinBitCoin 中使用

### 当前实现（Markdown 消息）

在 `environment/formatter_markdown.go` 中：

```go
func (f *MarkdownFormatter) Format(notif *Notification) string {
    var sb strings.Builder

    // 生成 Markdown 内容
    sb.WriteString(fmt.Sprintf("## 📊 %s\n\n", notif.Title))
    // ... 更多内容

    markdownContent := sb.String()

    // 发送到钉钉
    return markdownContent
}

// 在 task.go 中调用
markdownFormatter := NewMarkdownFormatter()
dingContent := markdownFormatter.Format(notif)
output.SendDingDingMarkdown("量化交易信号报告", dingContent)
```

### 升级为 ActionCard（添加按钮）

```go
// environment/task.go
func sendNotificationWithActionCard(nowTime time.Time, notif *Notification) {
    // 生成 Markdown 内容
    markdownFormatter := NewMarkdownFormatter()
    markdownText := markdownFormatter.Format(notif)

    // 创建 ActionCard（添加"查看详情"按钮）
    err := output.SendDingDingActionCardSingle(
        "📊 " + notif.Title,
        markdownText,
        "查看详情",
        "https://your-dashboard.com/details",  // 替换为实际的仪表板URL
        "0",  // 竖直排列
    )

    if err != nil {
        common.ErrorLogf("发送钉钉ActionCard失败: %v", err)
    }
}
```

### 升级为 FeedCard（图片卡片）

```go
// environment/task.go
func sendNotificationAsFeedCard(nowTime time.Time, notif *Notification) {
    // 使用第一个信号作为示例
    if len(notif.Signals) > 0 {
        signal := notif.Signals[0]

        // 生成标题和图片URL
        title := fmt.Sprintf("%s · %s %s",
            signal.Indicator,
            signal.Symbol,
            signal.Toward)

        err := output.SendDingDingFeedCard(
            title,
            "https://your-dashboard.com",  // 替换为实际的仪表板URL
            "https://your-image-url.com/chart.png",  // 替换为实际的图表URL
        )

        if err != nil {
            common.ErrorLogf("发送钉钉FeedCard失败: %v", err)
        }
    }
}
```

## 高级用法

### 自定义配置

```go
config := &output.DingDingConfig{
    URL:         "https://oapi.dingtalk.com/robot/send?access_token=",
    AccessToken: "your_token",
    BeforeSend: func(msgType string, data any) (string, any) {
        // 在发送前修改消息
        if msgType == "text" {
            if msg, ok := data.(output.DingDingTextMessage); ok {
                msg.Content = "[紧急]" + msg.Content
                return "", msg
            }
        }
        return "", data
    },
    AfterSend: func() {
        // 发送后的操作
        common.InfoLog("钉钉消息已发送")
    },
}

// 使用配置发送
err := output.SendDingDingWithConfig(config, "测试消息")
```

### 错误处理

```go
err := output.SendDingDingMarkdown("标题", "内容")
if err != nil {
    common.ErrorLogf("发送钉钉消息失败: %v", err)
    // 降级处理：使用其他通知方式
    output.SendEmail("备份通知", "钉钉发送失败，但这是备份")
}
```

### 多消息类型组合

```go
// 先发送 FeedCard（简洁展示）
output.SendDingDingFeedCard(
    "交易信号提醒",
    "https://dashboard.example.com",
    "https://example.com/chart.png",
)

// 再发送 Markdown（详细信息）
content := "## 详细信号分析\n" + detailedAnalysis
output.SendDingDingMarkdown("信号详情", content)
```

## 配置文件示例

```yaml
# config.yaml
dingding:
  url: "https://oapi.dingtalk.com/robot/send?access_token="
  accessToken: "your_access_token_here"

  # 可选：多个机器人
  robots:
    - name: "devops"
      accessToken: "token1"
    - name: "trading"
      accessToken: "token2"
```

## 注意事项

1. **消息长度限制**
   - text: 最多 4096 字节
   - link: title 最多 128 字节，text 最多 512 字节
   - markdown: title 最多 128 字节，text 最多 4096 字节
   - actionCard: title 最多 128 字节，text 最多 4096 字节
   - feedCard: title 最多 128 字节，text 最多 4096 字节

2. **频率限制**
   - 每个机器人每分钟最多发送 20 条消息
   - 建议实现消息去重和频率控制

3. **@所有人**
   - 需要在机器人安全设置中开启
   - 消息内容中包含 "@所有人" 或 "@all"

4. **图片限制**
   - 图片大小不超过 2MB
   - 支持 JPG、PNG 等格式
   - 建议使用 CDN 加速

## 向后兼容性

✅ **完全兼容** - 原有的 `SendDingDing()` 函数保持不变

```go
// 旧代码仍然有效
output.SendDingDing("纯文本消息")

// 新功能需要显式调用
output.SendDingDingMarkdown("标题", "内容")
output.SendDingDingActionCardSingle("标题", "内容", "按钮", "URL")
```

## 测试示例

```go
package main

import (
    "fmt"
    "github.com/898601566/sinCommon/output"
)

func main() {
    // 1. 发送文本消息
    err := output.SendDingDing("测试文本消息")
    if err != nil {
        fmt.Printf("发送失败: %v\n", err)
    }

    // 2. 发送 Link 消息
    err = output.SendDingDingLink(
        "五分钟学堂",
        "前端技术交流",
        "https://www.example.com",
        "https://pic.url",
    )
    if err != nil {
        fmt.Printf("发送失败: %v\n", err)
    }

    // 3. 发送 Markdown 消息
    markdown := "### 今日交易信号\n" +
        "> BTC: $96,800 📈\n" +
        "> ETH: $3,850 📉\n"
    err = output.SendDingDingMarkdown("交易信号", markdown)
    if err != nil {
        fmt.Printf("发送失败: %v\n", err)
    }

    // 4. 发送 ActionCard 消息（独立跳转）
    err = output.SendDingDingActionCardSingle(
        "建楼机器人优化",
        "xxx业务刚上线，用户反馈不是很热烈，希望提高一下曝光度。\n" +
            "### 20天时间，乔布斯干了什么？\n",
        "查看详情",
        "https://www.example.com",
    )
    if err != nil {
        fmt.Printf("发送失败: %v\n", err)
    }

    // 5. 发送 FeedCard 消息
    err = output.SendDingDingFeedCard(
        "这是 webhook 消息",
        "https://open.dingtalk.com/document/dingstart/custom-bot-send-message-type",
        "https://gw.alipayobjects.com/zos/skylark-tools/public/files/8b11de91e0fe.png",
    )
    if err != nil {
        fmt.Printf("发送失败: %v\n", err)
    }
}
```

## 常见问题

### Q: 如何发送带图片的消息？
A: 有三种方式：
1. **Markdown**: 使用 `![alt](url)` 语法
2. **ActionCard**: 在 text 字段中包含 Markdown 图片语法
3. **FeedCard**: 使用 picURL 字段

### Q: 如何添加多个按钮？
A: 使用 `SendDingDingActionCard()`，传入 `[]ActionCardBtn` 切片，最多 3 个按钮。

### Q: 如何让消息点击后跳转？
A: 根据场景选择：
- **Link**: 点击整个消息跳转
- **ActionCard**: 点击按钮跳转（支持多个按钮）
- **FeedCard**: 点击整个消息跳转

### Q: Markdown 语法不生效？
A: 确保使用正确的语法，参考文档支持的标签和格式。

## 总结

✅ **扩展完成** - 支持钉钉所有 5 种消息类型
✅ **向后兼容** - 原有代码无需修改
✅ **类型安全** - 使用结构体而非 map
✅ **易于使用** - 简洁的 API 设计
✅ **灵活配置** - 支持自定义配置和回调

根据不同场景选择合适的消息类型，提升用户体验！
