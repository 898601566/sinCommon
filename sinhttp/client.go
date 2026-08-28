package sinhttp

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/898601566/sinCommon/log"
)

const (
	httpDefaultTimeout   = 5 * time.Second
	httpProxyTimeout     = 10 * time.Second
	httpMaxRetryAttempts = 2
	httpRetrySleepTime   = time.Second
)

// Post 发送POST请求（使用共享的HTTP客户端）
// data 会自动执行 json.Marshal，配合 contentType 使用（如 "application/json"）
//
// 返回：响应主体字节；序列化失败、请求失败或读取失败时返回 nil（错误仅记录日志）
// 注意：本函数不返回 error，调用方必须对 nil 返回值做判空处理
func Post(url string, data any, contentType string) []byte {
	client := GetSharedClient() // 使用共享客户端
	jsonStr, err := json.Marshal(data)
	if err != nil {
		log.ErrorLog("Post json.Marshal", err, "url", url, "data", data)
		return nil
	}

	resp, err := client.Post(url, contentType, bytes.NewBuffer(jsonStr))
	if err != nil {
		log.ErrorLog("Post client.Post", err, "url", url, "data", data, "contentType", contentType)
		return nil
	}
	defer closeResponseBody(resp.Body)

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		log.ErrorLog("Post io.ReadAll", err, "url", url)
		return nil
	}
	return result
}

// Get 发送GET请求（使用共享的HTTP客户端）
// 共享客户端带连接池，整体超时 5 秒；超过 2 秒的请求会记录慢请求日志
//
// 返回：响应主体字节；请求失败或读取失败时返回 nil（错误仅记录日志）
// 注意：本函数不返回 error，调用方必须对 nil 返回值做判空处理
func Get(url string) []byte {
	startTime := time.Now()
	log.DebugLogf("[HTTP] GET 开始: %s", url)

	client := GetSharedClient() // 使用共享客户端，避免重复创建连接
	resp, err := client.Get(url)
	if err != nil {
		duration := time.Since(startTime)
		log.ErrorLog("Get client.Get", err, "url", url, "duration", duration)
		return nil
	}
	defer closeResponseBody(resp.Body)

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		duration := time.Since(startTime)
		log.ErrorLog("Get io.ReadAll", err, "url", url, "duration", duration)
		return nil
	}

	duration := time.Since(startTime)
	if duration > 2*time.Second {
		log.InfoLogf("[HTTP] GET 慢请求: %s (耗时: %v)", url, duration)
	} else {
		log.DebugLogf("[HTTP] GET 完成: %s (耗时: %v)", url, duration)
	}
	return result
}

// RequestByClient 使用自定义 Request 和 Client 发送请求
// 适合需要完全控制请求细节（方法、头、认证等）的场景
//
// 参数：
//   - req: 已构造完成的 HTTP 请求（nil 时直接返回 nil）
//   - client: 执行请求的客户端，可传入 GetSharedClient() 复用连接池
//
// 返回：响应主体字节；响应为 gzip 编码时自动解压；
// 请求失败、解压失败或读取失败时返回 nil（错误仅记录日志）
func RequestByClient(req *http.Request, client *http.Client) (content []byte) {
	if req == nil {
		log.ErrorLog("RequestByClient", "request is nil")
		return nil
	}
	rep, err := client.Do(req)
	if err != nil {
		log.ErrorLog("RequestByClient client.Do", err)
		return nil
	}
	if rep == nil {
		return nil
	}
	defer closeResponseBody(rep.Body)

	var reader io.Reader
	if isGzipEncoded(rep.Header) {
		gr, err := gzip.NewReader(rep.Body)
		if err != nil {
			log.ErrorLog("RequestByClient gzip.NewReader", err)
			return nil
		}
		defer gr.Close()
		reader = gr
	} else {
		reader = rep.Body
	}

	content, err = io.ReadAll(reader)
	if err != nil {
		log.ErrorLog("RequestByClient io.ReadAll", err)
		return nil
	}
	return content
}

// ProxyGet 发送代理GET请求（使用共享的代理HTTP客户端）
// 代理地址从 viper 的 proxyUrl 配置读取（未配置时退回直连客户端）
// 失败自动重试：最多重试 2 次，每次间隔 1 秒
//
// 参数：
//   - url: 目标地址
//   - header: 附加的请求头（如 Authorization）
//
// 返回：响应主体字节；所有重试均失败时返回 nil（错误仅记录日志）
func ProxyGet(url string, header map[string]string) []byte {
	const maxRetries = 2 // 最大重试次数
	startTime := time.Now()
	log.DebugLogf("[HTTP] ProxyGET 开始: %s", url)

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			log.InfoLogf("[HTTP] ProxyGET 重试第 %d 次: %s (已耗时: %v)", attempt, url, time.Since(startTime))
			time.Sleep(httpRetrySleepTime)
		}

		result, err := proxyGetOnce(url, header)
		if err != nil {
			lastErr = err
			duration := time.Since(startTime)
			log.ErrorLogf("[HTTP] ProxyGET 第 %d 次尝试失败: %v (耗时: %v)", attempt+1, err, duration)
			continue // 重试
		}

		// 成功获取数据
		duration := time.Since(startTime)
		if attempt > 0 {
			log.InfoLogf("[HTTP] ProxyGET 重试成功: %s (总耗时: %v)", url, duration)
		} else if duration > 5*time.Second {
			log.InfoLogf("[HTTP] ProxyGET 慢请求: %s (耗时: %v)", url, duration)
		} else {
			log.DebugLogf("[HTTP] ProxyGET 完成: %s (耗时: %v)", url, duration)
		}
		return result
	}

	// 所有尝试都失败
	duration := time.Since(startTime)
	log.ErrorLog("[HTTP] ProxyGET 达到最大重试次数", "url", url, "error", lastErr, "totalDuration", duration)
	return nil
}

// proxyGetOnce 单次尝试获取数据（无重试逻辑）
func proxyGetOnce(url string, header map[string]string) ([]byte, error) {
	client := GetSharedProxyClient() // 使用共享的代理客户端
	startTime := time.Now()

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	for headerKey, headerValue := range header {
		req.Header.Add(headerKey, headerValue)
	}

	// 使用 context 实现超时控制
	ctx, cancel := context.WithTimeout(req.Context(), httpProxyTimeout)
	defer cancel()
	req = req.WithContext(ctx)

	resp, err := client.Do(req)
	if err != nil {
		duration := time.Since(startTime)
		// 记录超时错误
		if ctx.Err() == context.DeadlineExceeded {
			log.ErrorLogf("[HTTP] proxyGetOnce 请求超时: %s (超时时间: %v, 实际耗时: %v)", url, httpProxyTimeout, duration)
			return nil, fmt.Errorf("request timeout after %v", httpProxyTimeout)
		}
		return nil, err
	}
	defer closeResponseBody(resp.Body)

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		duration := time.Since(startTime)
		log.ErrorLogf("[HTTP] proxyGetOnce 读取响应失败: %v (耗时: %v)", err, duration)
		return nil, err
	}

	duration := time.Since(startTime)
	if duration > httpProxyTimeout/2 {
		log.DebugLogf("[HTTP] proxyGetOnce 警告: 请求耗时较长 %s (耗时: %v)", url, duration)
	}

	return result, nil
}

// closeResponseBody 安全关闭响应体
func closeResponseBody(body io.ReadCloser) {
	err := body.Close()
	if err != nil {
		log.ErrorLog("closeResponseBody", err)
	}
}

// isGzipEncoded 检查响应是否使用gzip压缩
func isGzipEncoded(header http.Header) bool {
	encoding := header.Get("Content-Encoding")
	return strings.ToLower(encoding) == "gzip"
}
