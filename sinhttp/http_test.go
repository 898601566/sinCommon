package sinhttp

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestPost_Success 测试成功发送POST请求
func TestPost_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("期望方法 POST, 实际 %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "success"}`))
	}))
	defer server.Close()

	data := map[string]string{"key": "value"}
	result := Post(server.URL, data, "application/json")

	if result == nil {
		t.Fatal("期望返回数据, 实际为 nil")
	}

	var resp map[string]any
	err := json.Unmarshal(result, &resp)
	if err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}

	if resp["status"] != "success" {
		t.Errorf("期望 status=success, 实际 %v", resp["status"])
	}
}

// TestPost_InvalidURL 测试无效URL
func TestPost_InvalidURL(t *testing.T) {
	data := map[string]string{"key": "value"}
	result := Post("://invalid-url", data, "application/json")

	if result != nil {
		t.Error("期望返回 nil, 实际返回了数据")
	}
}

// TestPost_JSONMarshalError 测试JSON序列化失败
func TestPost_JSONMarshalError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// 传入无法序列化的数据（包含channel）
	data := map[string]any{"invalid": make(chan int)}
	result := Post(server.URL, data, "application/json")

	if result != nil {
		t.Error("JSON序列化失败时期望返回 nil")
	}
}

// TestGet_Success 测试成功发送GET请求
func TestGet_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Errorf("期望方法 GET, 实际 %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"result": "ok"}`))
	}))
	defer server.Close()

	result := Get(server.URL)

	if result == nil {
		t.Fatal("期望返回数据, 实际为 nil")
	}

	var resp map[string]any
	err := json.Unmarshal(result, &resp)
	if err != nil {
		t.Fatalf("解析响应失败: %v", err)
	}

	if resp["result"] != "ok" {
		t.Errorf("期望 result=ok, 实际 %v", resp["result"])
	}
}

// TestGet_InvalidURL 测试无效URL
func TestGet_InvalidURL(t *testing.T) {
	result := Get("://invalid-url")

	if result != nil {
		t.Error("期望返回 nil, 实际返回了数据")
	}
}

// TestGet_Timeout 测试超时场景
func TestGet_Timeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(6 * time.Second) // 超过默认5秒超时
		w.Write([]byte(`delayed`))
	}))
	defer server.Close()

	result := Get(server.URL)
	if result != nil {
		t.Error("超时场景期望返回 nil")
	}
}

// TestRequestByClient_Success 测试自定义Client发送请求成功
func TestRequestByClient_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`custom response`))
	}))
	defer server.Close()

	req, err := http.NewRequest("GET", server.URL, nil)
	if err != nil {
		t.Fatalf("创建请求失败: %v", err)
	}

	client := &http.Client{Timeout: httpDefaultTimeout}
	result := RequestByClient(req, client)

	if result == nil {
		t.Fatal("期望返回数据, 实际为 nil")
	}

	if string(result) != "custom response" {
		t.Errorf("期望 'custom response', 实际 '%s'", string(result))
	}
}

// TestRequestByClient_WithGzip 测试Gzip压缩响应
func TestRequestByClient_WithGzip(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		gz := gzip.NewWriter(w)
		defer gz.Close()
		gz.Write([]byte(`gzipped content`))
	}))
	defer server.Close()

	req, err := http.NewRequest("GET", server.URL, nil)
	if err != nil {
		t.Fatalf("创建请求失败: %v", err)
	}

	client := &http.Client{Timeout: httpDefaultTimeout}
	result := RequestByClient(req, client)

	if result == nil {
		t.Fatal("期望返回数据, 实际为 nil")
	}

	if string(result) != "gzipped content" {
		t.Errorf("期望 'gzipped content', 实际 '%s'", string(result))
	}
}

// TestRequestByClient_InvalidRequest 测试无效请求
func TestRequestByClient_InvalidRequest(t *testing.T) {
	// 创建一个nil请求
	var req *http.Request = nil
	client := &http.Client{Timeout: httpDefaultTimeout}

	// 应该处理nil请求而不panic
	result := RequestByClient(req, client)
	if result != nil {
		t.Error("nil请求时期望返回 nil")
	}
}

// TestRequestByClient_InvalidGzip 测试无效的Gzip响应
func TestRequestByClient_InvalidGzip(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		// 发送无效的gzip数据
		w.Write([]byte(`not valid gzip`))
	}))
	defer server.Close()

	req, err := http.NewRequest("GET", server.URL, nil)
	if err != nil {
		t.Fatalf("创建请求失败: %v", err)
	}

	client := &http.Client{Timeout: httpDefaultTimeout}
	result := RequestByClient(req, client)

	if result != nil {
		t.Error("无效gzip数据期望返回 nil")
	}
}

// Test_closeResponseBody 测试关闭响应体辅助函数
func Test_closeResponseBody(t *testing.T) {
	// 创建一个可关闭的响应体
	body := io.NopCloser(bytes.NewReader([]byte("test content")))

	// 这个函数不应该panic
	closeResponseBody(body)
}

// Test_isGzipEncoded 测试Gzip编码检查函数
func Test_isGzipEncoded(t *testing.T) {
	tests := []struct {
		name     string
		header   http.Header
		expected bool
	}{
		{
			name:     "Gzip编码",
			header:   http.Header{"Content-Encoding": []string{"gzip"}},
			expected: true,
		},
		{
			name:     "Gzip大写编码",
			header:   http.Header{"Content-Encoding": []string{"GZIP"}},
			expected: true,
		},
		{
			name:     "混合大小写",
			header:   http.Header{"Content-Encoding": []string{"Gzip"}},
			expected: true,
		},
		{
			name:     "非Gzip编码",
			header:   http.Header{"Content-Encoding": []string{"deflate"}},
			expected: false,
		},
		{
			name:     "无编码头",
			header:   http.Header{},
			expected: false,
		},
		{
			name:     "空编码值",
			header:   http.Header{"Content-Encoding": []string{""}},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isGzipEncoded(tt.header)
			if result != tt.expected {
				t.Errorf("isGzipEncoded() = %v, 期望 %v", result, tt.expected)
			}
		})
	}
}

// TestPost_ContentType 测试不同的Content-Type
func TestPost_ContentType(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ct := r.Header.Get("Content-Type")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(ct))
	}))
	defer server.Close()

	data := map[string]string{"test": "data"}

	contentTypes := []string{
		"application/json",
		"application/x-www-form-urlencoded",
		"text/plain",
	}

	for _, ct := range contentTypes {
		t.Run(ct, func(t *testing.T) {
			result := Post(server.URL, data, ct)
			if result == nil {
				t.Errorf("Content-Type %s: 期望返回数据", ct)
				return
			}

			if string(result) != ct {
				t.Errorf("Content-Type %s: 期望 '%s', 实际 '%s'", ct, ct, string(result))
			}
		})
	}
}

// TestRequestByClient_CustomHeaders 测试自定义请求头
func TestRequestByClient_CustomHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth != "Bearer token123" {
			t.Errorf("期望 Authorization: 'Bearer token123', 实际 '%s'", auth)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	req, err := http.NewRequest("GET", server.URL, nil)
	if err != nil {
		t.Fatalf("创建请求失败: %v", err)
	}

	req.Header.Set("Authorization", "Bearer token123")

	client := &http.Client{Timeout: httpDefaultTimeout}
	RequestByClient(req, client)
}

// TestGet_EmptyResponse 测试空响应
func TestGet_EmptyResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		// 不写入任何数据
	}))
	defer server.Close()

	result := Get(server.URL)

	if result == nil {
		t.Error("期望返回空字节数组, 实际为 nil")
	}

	if len(result) != 0 {
		t.Errorf("期望空响应, 实际长度 %d", len(result))
	}
}
