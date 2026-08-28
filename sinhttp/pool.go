package sinhttp

import (
	"net"
	"net/http"
	netUrl "net/url"
	"time"

	"github.com/898601566/sinCommon/log"

	"github.com/spf13/viper"
)

// 全局共享的 HTTP 客户端（带连接池）
var (
	// 普通HTTP客户端（用于直连请求）
	sharedHTTPClient = &http.Client{
		Timeout: httpDefaultTimeout,
		Transport: &http.Transport{
			// 连接池配置
			MaxIdleConns:        100,              // 最大空闲连接数
			MaxIdleConnsPerHost: 10,               // 每个Host的最大空闲连接数
			MaxConnsPerHost:     20,               // 每个Host的最大连接数（防止连接泄漏）
			IdleConnTimeout:     30 * time.Second, // 空闲连接超时（从90秒改为30秒）
			// TLS握手超时
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			// 响应头超时
			ResponseHeaderTimeout: httpDefaultTimeout,
			// 连接超时
			DialContext: (&net.Dialer{
				Timeout:   15 * time.Second, // 连接超时（从30秒改为15秒）
				KeepAlive: 30 * time.Second, // Keep-Alive 超时
			}).DialContext,
			// 不强制HTTP/2，避免连接复用导致的goroutine泄漏
			ForceAttemptHTTP2: false,
		},
	}

	// 代理HTTP客户端（用于需要代理的请求）
	sharedProxyHTTPClient *http.Client
)

// initSharedProxyClient 初始化共享的代理客户端
// 必须在 viper 配置加载后调用
func initSharedProxyClient() {
	proxyUrl := viper.GetString("proxyUrl")
	if proxyUrl == "" {
		sharedProxyHTTPClient = sharedHTTPClient // 回退到普通客户端
		return
	}

	proxyUrlParsed, err := netUrl.Parse(proxyUrl)
	if err != nil {
		log.ErrorLog("initSharedProxyClient 解析代理URL失败", err)
		sharedProxyHTTPClient = sharedHTTPClient
		return
	}

	sharedProxyHTTPClient = &http.Client{
		Timeout: httpProxyTimeout,
		Transport: &http.Transport{
			// 代理配置
			Proxy: func(_ *http.Request) (*netUrl.URL, error) {
				return proxyUrlParsed, nil
			},
			// 连接池配置（与普通客户端保持一致）
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   10,
			MaxConnsPerHost:       20,               // 每个Host的最大连接数（防止连接泄漏）
			IdleConnTimeout:       30 * time.Second, // 空闲连接超时（从90秒改为30秒）
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			ResponseHeaderTimeout: httpProxyTimeout,
			DialContext: (&net.Dialer{
				Timeout:   15 * time.Second, // 连接超时（从30秒改为15秒）
				KeepAlive: 30 * time.Second,
			}).DialContext,
			// 不强制HTTP/2
			ForceAttemptHTTP2: false,
		},
	}
}

// GetSharedClient 获取共享的HTTP客户端（推荐使用）
// 返回配置好连接池的HTTP客户端，避免重复创建
func GetSharedClient() *http.Client {
	return sharedHTTPClient
}

// GetSharedProxyClient 获取共享的代理HTTP客户端
// 返回配置好连接池和代理的HTTP客户端
// 首次调用时才初始化（懒加载），代理地址取自 viper 的 proxyUrl 配置；
// 因此本方法必须在 viper 加载配置之后调用，未配置代理时退回直连客户端
func GetSharedProxyClient() *http.Client {
	if sharedProxyHTTPClient == nil {
		initSharedProxyClient()
	}
	return sharedProxyHTTPClient
}

// GetHTTPStats 获取HTTP连接统计（用于调试）
// 返回普通客户端连接池的配置项：最大空闲连接总数/单host、单host连接上限、
// 空闲超时、是否强制HTTP2、连接超时、响应头超时
func GetHTTPStats() map[string]any {
	transport := sharedHTTPClient.Transport.(*http.Transport)
	return map[string]any{
		"max_idle_conns":          transport.MaxIdleConns,
		"max_idle_conns_per_host": transport.MaxIdleConnsPerHost,
		"max_conns_per_host":      transport.MaxConnsPerHost,
		"idle_conn_timeout":       transport.IdleConnTimeout.String(),
		"force_http2":             transport.ForceAttemptHTTP2,
		"dial_timeout":            "15s",
		"response_header_timeout": httpDefaultTimeout.String(),
	}
}
