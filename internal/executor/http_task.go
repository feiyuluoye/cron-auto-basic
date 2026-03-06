package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// HTTPTask HTTP请求任务执行器
type HTTPTask struct {
	client *http.Client
}

// HTTPConfig HTTP任务配置
type HTTPConfig struct {
	Type    TaskType            `json:"type"`
	URL     string              `json:"url"`
	Method  string              `json:"method"`
	Headers map[string]string   `json:"headers"`
	Body    string              `json:"body"`
	Timeout int                 `json:"timeout"` // 超时时间(秒)
}

// NewHTTPTask 创建新的HTTP任务执行器
func NewHTTPTask() *HTTPTask {
	return &HTTPTask{
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Name 返回执行器名称
func (t *HTTPTask) Name() string {
	return "http"
}

// Execute 执行HTTP请求
func (t *HTTPTask) Execute(ctx context.Context, taskData string) (string, error) {
	var config HTTPConfig
	if err := json.Unmarshal([]byte(taskData), &config); err != nil {
		return "", fmt.Errorf("invalid http task config: %w", err)
	}

	// 设置默认值
	if config.Method == "" {
		config.Method = "GET"
	}
	if config.Timeout > 0 {
		t.client.Timeout = time.Duration(config.Timeout) * time.Second
	}

	// 创建请求
	var body io.Reader
	if config.Body != "" {
		body = strings.NewReader(config.Body)
	}

	req, err := http.NewRequestWithContext(ctx, config.Method, config.URL, body)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头
	for key, value := range config.Headers {
		req.Header.Set(key, value)
	}

	// 发送请求
	resp, err := t.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	// 返回结果
	result := fmt.Sprintf("HTTP %s %s - Status: %d, Body: %s",
		config.Method, config.URL, resp.StatusCode, string(respBody))

	if resp.StatusCode >= 400 {
		return result, fmt.Errorf("http request failed with status %d", resp.StatusCode)
	}

	return result, nil
}
