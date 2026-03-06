当需要将定时任务的配置存储在 **SQLite** 中，并提供一个 **简易的前端管理界面** 时，我们需要在原有动态调度器的基础上，增加一个轻量级的 Web 服务，用于展示和操作任务配置。SQLite 作为嵌入式数据库，非常适合单机或小规模应用，配合 Go 的 `html/template` 或纯静态文件 + AJAX 可以快速搭建管理后台。

下面分步介绍如何实现：

---

## 1. 使用 SQLite 存储任务配置

### 1.1 安装 SQLite 驱动

```bash
go get github.com/mattn/go-sqlite3
```

### 1.2 表结构设计（适配 SQLite）

SQLite 的语法与 MySQL 类似，但注意：

- `AUTOINCREMENT` 关键字（MySQL 是 `AUTO_INCREMENT`）
- 使用 `INTEGER PRIMARY KEY AUTOINCREMENT` 实现自增
- `JSON` 类型在 SQLite 中可以用 `TEXT` 存储，应用层进行序列化/反序列化

```sql
CREATE TABLE IF NOT EXISTS cron_jobs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    cron_expr TEXT NOT NULL,
    status INTEGER NOT NULL DEFAULT 1,  -- 1启用 0禁用
    task_data TEXT,                     -- JSON 字符串
    version INTEGER NOT NULL DEFAULT 1,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### 1.3 数据库初始化

```go
import (
    "database/sql"
    _ "github.com/mattn/go-sqlite3"
)

func initDB(dbPath string) *sql.DB {
    db, err := sql.Open("sqlite3", dbPath)
    if err != nil {
        log.Fatal(err)
    }
    // 创建表（如果不存在）
    createTableSQL := `CREATE TABLE IF NOT EXISTS cron_jobs (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        name TEXT NOT NULL UNIQUE,
        cron_expr TEXT NOT NULL,
        status INTEGER NOT NULL DEFAULT 1,
        task_data TEXT,
        version INTEGER NOT NULL DEFAULT 1,
        updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
    );`
    _, err = db.Exec(createTableSQL)
    if err != nil {
        log.Fatal(err)
    }
    return db
}
```

---

## 2. 简易前端管理界面设计

### 2.1 技术选型

为了“简易”，我们采用：

- **后端**：Go 标准库 `net/http` 提供 API 和静态文件服务
- **前端**：纯 HTML + CSS (Bootstrap 5) + JavaScript (Fetch API)，无需构建工具
- **页面**：一个单页，展示任务列表，提供新增、编辑、启用/禁用、删除功能

### 2.2 页面布局

- 顶部标题
- “新增任务”按钮，点击弹出表单
- 任务列表表格，每行包含：任务名、Cron 表达式、状态（启用/禁用切换开关）、操作（编辑、删除）
- 编辑时使用同一表单（可复用新增表单）

### 2.3 后端 API 设计

为前端提供以下 RESTful 接口（JSON 格式）：

| 方法   | 路径                 | 功能             |
| ------ | -------------------- | ---------------- |
| GET    | /api/jobs            | 获取所有任务     |
| POST   | /api/jobs            | 新增任务         |
| PUT    | /api/jobs/:id        | 更新任务（全量） |
| DELETE | /api/jobs/:id        | 删除任务         |
| PATCH  | /api/jobs/:id/status | 仅切换启用状态   |

同时提供前端页面路由 `GET /` 返回 HTML 页面。

---

## 3. 整合动态调度器与 Web 服务

### 3.1 核心思路

- 保持之前的 `JobManager`，负责从 SQLite 加载任务并维护 cron 调度器。
- 增加一个 HTTP 服务，处理前端请求，操作数据库。
- 当通过 API 修改数据库后，需要**主动通知调度器更新**，以保证修改立即生效，而不是等待轮询（轮询仍可作为兜底）。

### 3.2 更新机制优化

我们可以在 `JobManager` 中增加一个方法 `ReloadJob(jobID int)`，用于重新加载单个任务（移除旧任务，添加新任务）。在 API 处理函数中，更新数据库后调用此方法。

如果任务数量不大，也可以直接全量重新加载（`LoadAllJobs`），但注意并发安全。

### 3.3 代码结构示例

```go
type JobManager struct {
    cron        *cron.Cron
    jobRegistry map[int]cron.EntryID
    db          *sql.DB
    mu          sync.RWMutex
}

// 全量加载所有启用任务
func (jm *JobManager) LoadAllJobs() error {
    rows, err := jm.db.Query(`SELECT id, name, cron_expr, task_data FROM cron_jobs WHERE status = 1`)
    if err != nil {
        return err
    }
    defer rows.Close()

    jm.mu.Lock()
    defer jm.mu.Unlock()

    // 清空现有注册表（简单起见先移除所有任务）
    for _, entryID := range jm.jobRegistry {
        jm.cron.Remove(entryID)
    }
    jm.jobRegistry = make(map[int]cron.EntryID)

    for rows.Next() {
        var id int
        var name, cronExpr string
        var taskData sql.NullString
        if err := rows.Scan(&id, &name, &cronExpr, &taskData); err != nil {
            return err
        }
        entryID, err := jm.cron.AddFunc(cronExpr, jm.makeJobFunc(id, name, taskData.String))
        if err != nil {
            log.Printf("failed to add job %s: %v", name, err)
            continue
        }
        jm.jobRegistry[id] = entryID
    }
    return nil
}

// 重新加载单个任务（用于更新后）
func (jm *JobManager) ReloadJob(jobID int) error {
    jm.mu.Lock()
    defer jm.mu.Unlock()

    // 查询当前任务信息
    var name, cronExpr string
    var status int
    var taskData sql.NullString
    err := jm.db.QueryRow(`SELECT name, cron_expr, status, task_data FROM cron_jobs WHERE id = ?`, jobID).
        Scan(&name, &cronExpr, &status, &taskData)
    if err != nil {
        if err == sql.ErrNoRows {
            // 任务已物理删除，从调度器移除
            if entryID, ok := jm.jobRegistry[jobID]; ok {
                jm.cron.Remove(entryID)
                delete(jm.jobRegistry, jobID)
            }
            return nil
        }
        return err
    }

    // 先移除旧任务（如果存在）
    if entryID, ok := jm.jobRegistry[jobID]; ok {
        jm.cron.Remove(entryID)
        delete(jm.jobRegistry, jobID)
    }

    if status == 1 { // 启用才添加
        newEntryID, err := jm.cron.AddFunc(cronExpr, jm.makeJobFunc(jobID, name, taskData.String))
        if err != nil {
            return err
        }
        jm.jobRegistry[jobID] = newEntryID
    }
    return nil
}
```

### 3.4 HTTP 服务与 API 实现

使用标准库 `net/http` 和 `encoding/json`。

```go
type JobManagerServer struct {
    manager *JobManager
    db      *sql.DB
}

func (s *JobManagerServer) RegisterRoutes(mux *http.ServeMux) {
    mux.HandleFunc("/", s.serveHome)
    mux.HandleFunc("/api/jobs", s.handleJobs)
    mux.HandleFunc("/api/jobs/", s.handleJob) // 处理 /api/jobs/{id}
}

func (s *JobManagerServer) serveHome(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/" {
        http.NotFound(w, r)
        return
    }
    // 返回 HTML 页面（可用 embed 嵌入）
    http.ServeFile(w, r, "static/index.html")
}

// GET /api/jobs 返回所有任务
// POST /api/jobs 创建任务
func (s *JobManagerServer) handleJobs(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        rows, err := s.db.Query(`SELECT id, name, cron_expr, status, task_data, updated_at FROM cron_jobs`)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        defer rows.Close()
        var jobs []map[string]interface{}
        for rows.Next() {
            var id int
            var name, cronExpr, updatedAt string
            var status int
            var taskData sql.NullString
            rows.Scan(&id, &name, &cronExpr, &status, &taskData, &updatedAt)
            job := map[string]interface{}{
                "id":         id,
                "name":       name,
                "cron_expr":  cronExpr,
                "status":     status,
                "task_data":  taskData.String,
                "updated_at": updatedAt,
            }
            jobs = append(jobs, job)
        }
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(jobs)

    case http.MethodPost:
        var job struct {
            Name     string `json:"name"`
            CronExpr string `json:"cron_expr"`
            TaskData string `json:"task_data"`
        }
        if err := json.NewDecoder(r.Body).Decode(&job); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        // 插入数据库
        result, err := s.db.Exec(`INSERT INTO cron_jobs (name, cron_expr, task_data) VALUES (?, ?, ?)`,
            job.Name, job.CronExpr, job.TaskData)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        id, _ := result.LastInsertId()
        // 重新加载该任务
        s.manager.ReloadJob(int(id))
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(map[string]interface{}{"id": id})

    default:
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}

// 处理单个任务：PUT /api/jobs/{id} 更新，DELETE 删除，PATCH /api/jobs/{id}/status 切换状态
func (s *JobManagerServer) handleJob(w http.ResponseWriter, r *http.Request) {
    // 解析 ID
    path := strings.TrimPrefix(r.URL.Path, "/api/jobs/")
    if path == "" {
        http.Error(w, "missing id", http.StatusBadRequest)
        return
    }
    // 可能包含子路径如 /status
    parts := strings.SplitN(path, "/", 2)
    id, err := strconv.Atoi(parts[0])
    if err != nil {
        http.Error(w, "invalid id", http.StatusBadRequest)
        return
    }

    if len(parts) == 2 && parts[1] == "status" {
        // PATCH /api/jobs/{id}/status 切换状态
        if r.Method != http.MethodPatch {
            http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
            return
        }
        var statusUpdate struct{ Status int }
        if err := json.NewDecoder(r.Body).Decode(&statusUpdate); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        _, err = s.db.Exec(`UPDATE cron_jobs SET status = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, statusUpdate.Status, id)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        s.manager.ReloadJob(id)
        w.WriteHeader(http.StatusOK)
        return
    }

    // 处理 PUT 和 DELETE
    switch r.Method {
    case http.MethodPut:
        var job struct {
            Name     string `json:"name"`
            CronExpr string `json:"cron_expr"`
            TaskData string `json:"task_data"`
            Status   int    `json:"status"`
        }
        if err := json.NewDecoder(r.Body).Decode(&job); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        _, err = s.db.Exec(`UPDATE cron_jobs SET name=?, cron_expr=?, task_data=?, status=?, updated_at=CURRENT_TIMESTAMP WHERE id=?`,
            job.Name, job.CronExpr, job.TaskData, job.Status, id)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        s.manager.ReloadJob(id)
        w.WriteHeader(http.StatusOK)

    case http.MethodDelete:
        _, err = s.db.Exec(`DELETE FROM cron_jobs WHERE id=?`, id)
        if err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        // 从调度器中移除
        s.manager.ReloadJob(id) // ReloadJob 会处理物理删除的情况
        w.WriteHeader(http.StatusNoContent)

    default:
        http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
    }
}
```

### 3.5 前端页面示例 (static/index.html)

使用 Bootstrap 5 和原生 JavaScript。关键部分如下：

```html
<!DOCTYPE html>
<html>
  <head>
    <title>Cron Job Manager</title>
    <link
      href="https://cdn.jsdelivr.net/npm/bootstrap@5.1.3/dist/css/bootstrap.min.css"
      rel="stylesheet"
    />
  </head>
  <body>
    <div class="container mt-4">
      <h1>定时任务管理</h1>
      <button
        class="btn btn-primary mb-3"
        data-bs-toggle="modal"
        data-bs-target="#jobModal"
        onclick="clearForm()"
      >
        新增任务
      </button>
      <table class="table table-bordered">
        <thead>
          <tr>
            <th>ID</th>
            <th>名称</th>
            <th>Cron表达式</th>
            <th>状态</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody id="job-list"></tbody>
      </table>
    </div>

    <!-- 新增/编辑模态框 -->
    <div class="modal fade" id="jobModal" tabindex="-1">
      <div class="modal-dialog">
        <div class="modal-content">
          <div class="modal-header">
            <h5 class="modal-title" id="modalTitle">新增任务</h5>
            <button
              type="button"
              class="btn-close"
              data-bs-dismiss="modal"
            ></button>
          </div>
          <div class="modal-body">
            <form id="jobForm">
              <input type="hidden" id="jobId" />
              <div class="mb-3">
                <label>任务名称</label>
                <input type="text" class="form-control" id="name" required />
              </div>
              <div class="mb-3">
                <label>Cron表达式</label>
                <input
                  type="text"
                  class="form-control"
                  id="cronExpr"
                  required
                  placeholder="*/5 * * * * *"
                />
              </div>
              <div class="mb-3">
                <label>任务数据 (JSON)</label>
                <textarea
                  class="form-control"
                  id="taskData"
                  rows="3"
                ></textarea>
              </div>
              <div class="mb-3 form-check">
                <input
                  type="checkbox"
                  class="form-check-input"
                  id="status"
                  checked
                />
                <label class="form-check-label">启用</label>
              </div>
            </form>
          </div>
          <div class="modal-footer">
            <button
              type="button"
              class="btn btn-secondary"
              data-bs-dismiss="modal"
            >
              取消
            </button>
            <button type="button" class="btn btn-primary" onclick="saveJob()">
              保存
            </button>
          </div>
        </div>
      </div>
    </div>

    <script>
      async function fetchJobs() {
        const res = await fetch("/api/jobs");
        const jobs = await res.json();
        const tbody = document.getElementById("job-list");
        tbody.innerHTML = "";
        jobs.forEach((job) => {
          const tr = document.createElement("tr");
          tr.innerHTML = `
                    <td>${job.id}</td>
                    <td>${job.name}</td>
                    <td>${job.cron_expr}</td>
                    <td>
                        <div class="form-check form-switch">
                            <input class="form-check-input" type="checkbox" ${job.status == 1 ? "checked" : ""} onchange="toggleStatus(${job.id}, this.checked)">
                        </div>
                    </td>
                    <td>
                        <button class="btn btn-sm btn-warning" onclick="editJob(${job.id})">编辑</button>
                        <button class="btn btn-sm btn-danger" onclick="deleteJob(${job.id})">删除</button>
                    </td>
                `;
          tbody.appendChild(tr);
        });
      }

      async function toggleStatus(id, enabled) {
        await fetch(`/api/jobs/${id}/status`, {
          method: "PATCH",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ status: enabled ? 1 : 0 }),
        });
        fetchJobs();
      }

      async function deleteJob(id) {
        if (confirm("确定删除？")) {
          await fetch(`/api/jobs/${id}`, { method: "DELETE" });
          fetchJobs();
        }
      }

      function clearForm() {
        document.getElementById("jobId").value = "";
        document.getElementById("name").value = "";
        document.getElementById("cronExpr").value = "";
        document.getElementById("taskData").value = "";
        document.getElementById("status").checked = true;
        document.getElementById("modalTitle").innerText = "新增任务";
      }

      async function editJob(id) {
        // 获取任务详情（简单起见可以再次请求所有任务，或者增加一个GET /api/jobs/:id接口）
        const res = await fetch("/api/jobs");
        const jobs = await res.json();
        const job = jobs.find((j) => j.id == id);
        if (job) {
          document.getElementById("jobId").value = job.id;
          document.getElementById("name").value = job.name;
          document.getElementById("cronExpr").value = job.cron_expr;
          document.getElementById("taskData").value = job.task_data;
          document.getElementById("status").checked = job.status == 1;
          document.getElementById("modalTitle").innerText = "编辑任务";
          new bootstrap.Modal(document.getElementById("jobModal")).show();
        }
      }

      async function saveJob() {
        const id = document.getElementById("jobId").value;
        const data = {
          name: document.getElementById("name").value,
          cron_expr: document.getElementById("cronExpr").value,
          task_data: document.getElementById("taskData").value,
          status: document.getElementById("status").checked ? 1 : 0,
        };
        let url = "/api/jobs";
        let method = "POST";
        if (id) {
          url = `/api/jobs/${id}`;
          method = "PUT";
        }
        await fetch(url, {
          method: method,
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(data),
        });
        bootstrap.Modal.getInstance(document.getElementById("jobModal")).hide();
        fetchJobs();
      }

      // 初始化加载
      fetchJobs();
    </script>
    <script src="https://cdn.jsdelivr.net/npm/bootstrap@5.1.3/dist/js/bootstrap.bundle.min.js"></script>
  </body>
</html>
```

---

## 4. 启动整合服务

```go
func main() {
    db := initDB("cron.db")
    defer db.Close()

    manager := &JobManager{
        cron:        cron.New(cron.WithSeconds()),
        jobRegistry: make(map[int]cron.EntryID),
        db:          db,
    }

    // 加载初始任务
    if err := manager.LoadAllJobs(); err != nil {
        log.Fatal(err)
    }
    manager.cron.Start()

    // 可选：启动一个后台轮询，作为兜底同步（间隔可设长一些，如30秒）
    go func() {
        ticker := time.NewTicker(30 * time.Second)
        for range ticker.C {
            manager.LoadAllJobs() // 全量重新加载（简单但可能开销大）
        }
    }()

    // 设置 HTTP 路由
    mux := http.NewServeMux()
    server := &JobManagerServer{manager: manager, db: db}
    server.RegisterRoutes(mux)

    srv := &http.Server{
        Addr:    ":8080",
        Handler: mux,
    }

    // 优雅关闭
    go func() {
        sigCh := make(chan os.Signal, 1)
        signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
        <-sigCh
        log.Println("shutting down...")
        ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
        defer cancel()
        if err := srv.Shutdown(ctx); err != nil {
            log.Fatal(err)
        }
        // 停止 cron，等待正在执行的任务完成
        <-manager.cron.Stop().Done()
    }()

    log.Println("server started at :8080")
    if err := srv.ListenAndServe(); err != http.ErrServerClosed {
        log.Fatal(err)
    }
}
```

---

## 5. 注意事项

### 5.1 SQLite 并发写

- SQLite 支持并发读，但写操作会锁定整个数据库。我们的 API 操作频率不高，且每次写操作很快，一般没问题。如果担心，可以使用 `_busy_timeout` 参数或采用写队列。
- 可以在打开数据库时设置：`db.SetMaxOpenConns(1)` 强制单连接，避免并发写冲突。

### 5.2 前端界面简易性

- 使用 Bootstrap 和原生 JS，无需构建，适合小型项目。
- 如果需要更丰富的交互（如 Cron 表达式校验），可引入第三方库，但保持简单。

### 5.3 任务数据字段

- `task_data` 作为 JSON 字符串存储，前端可以自由输入，但需注意格式正确性（后端可验证）。

### 5.4 安全

- 该界面没有鉴权，适合内网管理。如果需要，可增加简单的 HTTP Basic Auth 或 session 验证。

### 5.5 轮询 vs 主动更新

- 我们采用了 API 修改后立即调用 `ReloadJob`，保证了实时性。
- 后台的轮询作为兜底，防止因某些原因导致不一致（例如直接操作数据库）。轮询间隔可设长一些，减少开销。

---

## 6. 总结

通过上述方案，我们成功地将定时任务配置迁移到 SQLite，并实现了一个简易但功能完整的前端管理界面。核心要点：

- 使用 SQLite 替代 MySQL，调整表定义和驱动。
- 后端提供 REST API 供前端调用，并在修改数据库后主动更新调度器。
- 前端单页应用通过 Fetch API 与后端交互，操作直观。
- 整合了 cron 调度器、Web 服务和数据库，形成一个自包含的定时任务管理系统。

这个方案既满足了动态配置的需求，又提供了便捷的管理方式，适合中小规模项目快速落地。你可以根据实际需求进一步扩展，例如添加任务执行日志、支持更复杂的任务参数等。
