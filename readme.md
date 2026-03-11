# 定时任务管理系统

一个基于 Go 和 Web 技术的动态定时任务管理系统，支持任务的创建、编辑、启用/禁用、删除和执行日志查看。可作为二次开发的基础框架。

## 功能特点

### 后端特性

- **动态任务调度**: 基于 `robfig/cron/v3` 实现的高性能任务调度器
- **可扩展执行器**: 支持 HTTP、Shell、数据处理、日志记录等多种任务类型
- **SQLite 数据存储**: 轻量级数据库，支持任务配置和执行日志存储
- **并发安全**: 使用读写锁保护共享资源，确保多线程安全
- **任务超时控制**: 可配置的任务执行超时时间，防止任务卡死
- **恐慌恢复**: 任务执行中的异常会被捕获并记录，不影响调度器运行
- **优雅关闭**: 支持优雅关闭，等待正在执行的任务完成
- **RESTful API**: 提供完整的 REST API 接口，支持任务的 CRUD 操作
- **WebSocket 实时推送**: 支持任务执行状态的实时推送
- **执行日志**: 详细记录任务执行情况，包括执行时间、耗时、状态和输出

### 前端特性

- **现代化界面**: 基于 Tailwind CSS 的简洁清晰的用户界面
- **响应式设计**: 适配不同屏幕尺寸的设备
- **实时更新**: 支持 WebSocket 连接，实时更新任务状态
- **模块化架构**: 前端代码模块化，易于维护和扩展
- **任务管理**: 直观的任务创建、编辑、启用/禁用和删除操作
- **日志查看**: 详细的任务执行日志查看和筛选
- **统计分析**: 任务执行情况的统计分析和可视化展示

## 项目结构

```
cron-auto/
├── main.go                           # 应用入口
├── go.mod                            # Go模块定义
├── go.sum                            # 依赖校验
├── readme.md                         # 项目说明
├── internal/
│   ├── api/                          # API层
│   │   ├── server.go                 # HTTP服务器和路由
│   │   ├── jobs.go                   # 任务API处理器
│   │   ├── logs.go                   # 日志API处理器
│   │   ├── stats.go                  # 统计API处理器
│   │   └── websocket.go              # WebSocket处理器
│   ├── config/                       # 配置层
│   │   └── config.go                 # 配置管理
│   ├── database/                     # 数据层
│   │   ├── database.go               # 数据库初始化
│   │   ├── queries.go                # 任务查询操作
│   │   └── logs.go                   # 日志操作
│   ├── scheduler/                    # 调度层
│   │   └── scheduler.go              # 任务调度器
│   └── executor/                     # 执行器层
│       ├── executor.go               # 执行器接口和注册表
│       ├── http_task.go              # HTTP请求执行器
│       ├── shell_task.go             # Shell命令执行器
│       ├── data_task.go              # 数据处理执行器
│       └── logging_task.go           # 日志记录执行器
├── web/
│   ├── index.html                    # 主页面
│   └── static/
│       └── js/
│           ├── api.js                # API请求封装
│           ├── websocket.js          # WebSocket封装
│           ├── ui.js                 # UI工具函数
│           └── app.js                # 主应用逻辑
└── dosc/
    ├── cron.md                       # 动态定时器设计文档
    └── web.md                        # Web管理界面设计文档
```

## 技术栈

### 后端

- Go 1.21+
- robfig/cron/v3 (任务调度)
- SQLite (数据存储)
- gorilla/mux (HTTP 路由)
- gorilla/websocket (WebSocket)
- rs/cors (跨域支持)

### 前端

- HTML5
- Tailwind CSS (UI 框架)
- 原生 JavaScript (ES6+)
- Font Awesome (图标)

## 安装与运行

### 环境要求

- Go 1.21 或更高版本
- 现代浏览器 (Chrome, Firefox, Safari, Edge)

### 快速开始

```bash
# 1. 克隆项目
git clone <repository-url>
cd cron-auto

# 2. 安装依赖
go mod download

# 3. 运行项目
go run main.go

# 4. 访问应用
# 打开浏览器访问: http://localhost:8080
```

### 构建部署

```bash
# 构建
go build -o cron-auto

# 运行
./cron-auto
```

### 配置选项

项目支持通过环境变量进行配置:

| 环境变量 | 说明 | 默认值 |
|---------|------|--------|
| `SERVER_ADDRESS` | 服务器监听地址 | `:8080` |
| `DB_PATH` | SQLite 数据库文件路径 | `./cron.db` |
| `SCHEDULER_CONCURRENT_JOBS` | 并发任务数 | `10` |
| `SCHEDULER_JOB_TIMEOUT` | 任务超时时间(秒) | `300` |

示例:

```bash
export SERVER_ADDRESS=:9090
export DB_PATH=/data/cron.db
export SCHEDULER_JOB_TIMEOUT=600
./cron-auto
```

## 任务执行器

系统支持四种任务执行器，通过任务数据中的 `type` 字段指定：

### 1. HTTP 任务 (http)

执行 HTTP 请求：

```json
{
  "type": "http",
  "url": "https://api.example.com/endpoint",
  "method": "GET",
  "headers": {
    "Authorization": "Bearer token"
  },
  "body": "",
  "timeout": 30
}
```

### 2. Shell 任务 (shell)

执行 Shell 命令：

```json
{
  "type": "shell",
  "command": "echo",
  "args": ["Hello, World!"],
  "dir": "/tmp",
  "timeout": 60
}
```

### 3. 数据处理任务 (data)

执行数据处理操作：

```json
{
  "type": "data",
  "operation": "generate",
  "format": "uuid"
}
```

支持的操作：
- `transform`: 数据转换 (json/upper/lower)
- `aggregate`: 数据聚合 (count/length/words)
- `validate`: 数据验证 (json/nonempty)
- `generate`: 数据生成 (uuid/timestamp/random)

### 4. 日志任务 (logging)

记录日志：

```json
{
  "type": "logging",
  "message": "系统运行正常",
  "level": "info"
}
```

支持的日志级别：`info`, `warn`, `error`

## API 文档

### 任务管理

| 方法 | 路径 | 说明 |
|-----|------|------|
| GET | `/api/jobs` | 获取所有任务 |
| POST | `/api/jobs` | 创建新任务 |
| GET | `/api/jobs/{id}` | 获取单个任务详情 |
| PUT | `/api/jobs/{id}` | 更新任务 |
| DELETE | `/api/jobs/{id}` | 删除任务 |
| PATCH | `/api/jobs/{id}/status` | 切换任务状态 |

### 日志管理

| 方法 | 路径 | 说明 |
|-----|------|------|
| GET | `/api/logs?limit=50` | 获取最近的执行日志 |
| GET | `/api/jobs/{id}/logs?limit=50` | 获取指定任务的日志 |

### 系统信息

| 方法 | 路径 | 说明 |
|-----|------|------|
| GET | `/api/stats` | 获取系统统计 |
| GET | `/api/health` | 健康检查 |
| GET | `/ws` | WebSocket 连接 |

## Cron 表达式

系统支持 6 位 Cron 表达式，格式为: `秒 分 时 日 月 星期`

常用示例：

| 表达式 | 说明 |
|-------|------|
| `*/5 * * * * *` | 每 5 秒执行一次 |
| `0 */1 * * * *` | 每 1 分钟执行一次 |
| `0 0 */1 * * *` | 每 1 小时执行一次 |
| `0 0 0 */1 * *` | 每天执行一次 |
| `0 0 0 * * 0` | 每周日执行一次 |

## 二次开发

### 添加新的执行器

1. 在 `internal/executor/` 目录创建新文件
2. 实现 `TaskExecutor` 接口
3. 在 `executor.go` 的 `init()` 中注册

```go
// 示例：自定义执行器
type CustomTask struct{}

func (t *CustomTask) Name() string {
    return "custom"
}

func (t *CustomTask) Execute(ctx context.Context, taskData string) (string, error) {
    // 实现你的逻辑
    return "done", nil
}

// 注册
DefaultRegistry.Register(TaskType("custom"), &CustomTask{})
```

### 扩展前端功能

前端代码已模块化，可在对应文件中扩展：

- `api.js`: 添加新的 API 调用
- `websocket.js`: 扩展 WebSocket 事件处理
- `ui.js`: 添加新的 UI 工具函数
- `app.js`: 扩展应用主逻辑

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！
# cron-auto-basic
