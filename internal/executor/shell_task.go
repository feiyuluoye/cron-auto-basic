package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// ShellTask Shell命令任务执行器
type ShellTask struct{}

// ShellConfig Shell任务配置
type ShellConfig struct {
	Type    TaskType `json:"type"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Dir     string   `json:"dir"`     // 工作目录
	Timeout int      `json:"timeout"` // 超时时间(秒)
}

// NewShellTask 创建新的Shell任务执行器
func NewShellTask() *ShellTask {
	return &ShellTask{}
}

// Name 返回执行器名称
func (t *ShellTask) Name() string {
	return "shell"
}

// Execute 执行Shell命令
func (t *ShellTask) Execute(ctx context.Context, taskData string) (string, error) {
	var config ShellConfig
	if err := json.Unmarshal([]byte(taskData), &config); err != nil {
		return "", fmt.Errorf("invalid shell task config: %w", err)
	}

	// 设置超时
	if config.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(config.Timeout)*time.Second)
		defer cancel()
	}

	// 创建命令
	cmd := exec.CommandContext(ctx, config.Command, config.Args...)

	// 设置工作目录
	if config.Dir != "" {
		cmd.Dir = config.Dir
	}

	// 执行命令
	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("shell command failed: %w", err)
	}

	// 返回结果
	result := strings.TrimSpace(string(output))
	if result == "" {
		result = "Command executed successfully"
	}

	return result, nil
}
