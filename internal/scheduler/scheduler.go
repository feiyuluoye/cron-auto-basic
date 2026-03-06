package scheduler

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"cron-auto/internal/config"
	"cron-auto/internal/database"
	"cron-auto/internal/executor"

	"github.com/robfig/cron/v3"
)

// JobManager 任务管理器
type JobManager struct {
	db          *database.DB
	cron        *cron.Cron
	jobRegistry map[int]cron.EntryID
	mu          sync.RWMutex
	config      *config.SchedulerConfig
	ctx         context.Context
	cancel      context.CancelFunc
	stopCh      chan struct{}
}

// New 创建新的任务管理器
func New(db *database.DB) *JobManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &JobManager{
		db:          db,
		cron:        cron.New(cron.WithSeconds()),
		jobRegistry: make(map[int]cron.EntryID),
		config:      &config.Load().Scheduler,
		ctx:         ctx,
		cancel:      cancel,
		stopCh:      make(chan struct{}),
	}
}

// Start 启动调度器
func (jm *JobManager) Start() error {
	// 加载初始任务
	if err := jm.loadJobs(); err != nil {
		return fmt.Errorf("failed to load jobs: %w", err)
	}

	// 启动cron调度器
	jm.cron.Start()

	// 启动变更监听
	go jm.watchChanges()

	// 启动日志清理任务
	go jm.cleanOldLogs()

	log.Println("Scheduler started successfully")
	return nil
}

// Shutdown 优雅关闭调度器
func (jm *JobManager) Shutdown(ctx context.Context) error {
	// 取消上下文
	jm.cancel()

	// 停止cron调度器，等待正在执行的任务完成
	shutdownCtx := jm.cron.Stop()

	select {
	case <-shutdownCtx.Done():
		log.Println("All jobs completed, scheduler shutdown")
	case <-ctx.Done():
		log.Println("Scheduler shutdown timeout, forcing exit")
	case <-time.After(30 * time.Second):
		log.Println("Scheduler shutdown timeout, forcing exit")
	}

	close(jm.stopCh)
	return nil
}

// loadJobs 加载所有启用的任务
func (jm *JobManager) loadJobs() error {
	jobs, err := jm.db.GetActiveJobs()
	if err != nil {
		return err
	}

	jm.mu.Lock()
	defer jm.mu.Unlock()

	for _, job := range jobs {
		entryID, err := jm.cron.AddFunc(job.CronExpr, jm.makeJobFunc(job))
		if err != nil {
			log.Printf("Failed to add job %s (id=%d): %v", job.Name, job.ID, err)
			continue
		}
		jm.jobRegistry[job.ID] = entryID
		log.Printf("Loaded job: %s (id=%d) with cron %s", job.Name, job.ID, job.CronExpr)
	}

	return nil
}

// makeJobFunc 创建任务执行函数
func (jm *JobManager) makeJobFunc(job database.Job) func() {
	return func() {
		// 创建带超时的上下文
		ctx, cancel := context.WithTimeout(jm.ctx, time.Duration(jm.config.JobTimeout)*time.Second)
		defer cancel()

		// 记录开始时间
		startedAt := time.Now()
		log.Printf("Job %s (id=%d) started at %s", job.Name, job.ID, startedAt.Format(time.RFC3339))

		// 创建日志记录
		jobLog := &database.JobLog{
			JobID:     job.ID,
			StartedAt: startedAt,
			Status:    "running",
		}

		// 使用通道捕获结果
		resultCh := make(chan jobResult, 1)

		// 在goroutine中执行任务
		go func() {
			defer func() {
				if r := recover(); r != nil {
					resultCh <- jobResult{
						status: "failed",
						err:    fmt.Errorf("panic: %v", r),
					}
				}
			}()

			// 执行实际任务逻辑
			output, err := jm.executeJob(ctx, job)
			status := "success"
			if err != nil {
				status = "failed"
			}

			resultCh <- jobResult{
				status: status,
				output: output,
				err:    err,
			}
		}()

		// 等待任务完成或超时
		select {
		case result := <-resultCh:
			// 任务完成
			finishedAt := time.Now()
			duration := int(finishedAt.Sub(startedAt).Milliseconds())

			jobLog.FinishedAt = &finishedAt
			jobLog.DurationMs = &duration
			jobLog.Status = result.status
			jobLog.Output = result.output
			if result.err != nil {
				jobLog.Error = result.err.Error()
			}

			log.Printf("Job %s (id=%d) completed in %dms with status: %s",
				job.Name, job.ID, duration, result.status)

		case <-ctx.Done():
			// 任务超时
			finishedAt := time.Now()
			duration := int(finishedAt.Sub(startedAt).Milliseconds())

			jobLog.FinishedAt = &finishedAt
			jobLog.DurationMs = &duration
			jobLog.Status = "timeout"
			jobLog.Error = "Job execution timeout"

			log.Printf("Job %s (id=%d) timed out after %dms", job.Name, job.ID, duration)
		}

		// 保存执行日志
		if err := jm.db.CreateJobLog(jobLog); err != nil {
			log.Printf("Failed to save job log for job %s (id=%d): %v", job.Name, job.ID, err)
		}
	}
}

// jobResult 任务执行结果
type jobResult struct {
	status string
	output string
	err    error
}

// executeJob 执行实际任务逻辑
func (jm *JobManager) executeJob(ctx context.Context, job database.Job) (string, error) {
	// 使用执行器注册表执行任务
	return executor.DefaultRegistry.Execute(ctx, job.TaskData)
}

// watchChanges 监听数据库变更
func (jm *JobManager) watchChanges() {
	ticker := time.NewTicker(10 * time.Second) // 每10秒检查一次
	defer ticker.Stop()

	var lastCheck time.Time

	for {
		select {
		case <-jm.ctx.Done():
			return
		case <-ticker.C:
			jm.syncJobs(lastCheck)
			lastCheck = time.Now()
		}
	}
}

// syncJobs 同步任务变更
func (jm *JobManager) syncJobs(since time.Time) {
	changedJobs, err := jm.db.GetChangedJobs(since)
	if err != nil {
		log.Printf("Failed to get changed jobs: %v", err)
		return
	}

	if len(changedJobs) == 0 {
		return
	}

	jm.mu.Lock()
	defer jm.mu.Unlock()

	for _, job := range changedJobs {
		oldEntryID, exists := jm.jobRegistry[job.ID]

		if job.Status == 0 { // 禁用状态，需要移除任务
			if exists {
				jm.cron.Remove(oldEntryID)
				delete(jm.jobRegistry, job.ID)
				log.Printf("Removed job %s (id=%d)", job.Name, job.ID)
			}
		} else { // 启用状态，添加或更新
			if exists {
				// 先移除旧任务
				jm.cron.Remove(oldEntryID)
				delete(jm.jobRegistry, job.ID)
			}
			// 注册新任务
			newEntryID, err := jm.cron.AddFunc(job.CronExpr, jm.makeJobFunc(job))
			if err != nil {
				log.Printf("Failed to update job %s (id=%d): %v", job.Name, job.ID, err)
				continue
			}
			jm.jobRegistry[job.ID] = newEntryID
			log.Printf("Updated job %s (id=%d) with cron %s", job.Name, job.ID, job.CronExpr)
		}
	}
}

// cleanOldLogs 定期清理旧日志
func (jm *JobManager) cleanOldLogs() {
	ticker := time.NewTicker(24 * time.Hour) // 每天清理一次
	defer ticker.Stop()

	for {
		select {
		case <-jm.ctx.Done():
			return
		case <-ticker.C:
			// 保留最近30天的日志
			if err := jm.db.CleanOldLogs(30); err != nil {
				log.Printf("Failed to clean old logs: %v", err)
			}
		}
	}
}

// ReloadJob 重新加载单个任务
func (jm *JobManager) ReloadJob(jobID int) error {
	job, err := jm.db.GetJobByID(jobID)
	if err != nil {
		// 任务不存在（已删除），从调度器移除
		jm.mu.Lock()
		if entryID, ok := jm.jobRegistry[jobID]; ok {
			jm.cron.Remove(entryID)
			delete(jm.jobRegistry, jobID)
			log.Printf("Removed deleted job (id=%d) from scheduler", jobID)
		}
		jm.mu.Unlock()
		return nil
	}

	jm.mu.Lock()
	defer jm.mu.Unlock()

	// 先移除旧任务（如果存在）
	if entryID, ok := jm.jobRegistry[jobID]; ok {
		jm.cron.Remove(entryID)
		delete(jm.jobRegistry, jobID)
	}

	// 如果任务启用，添加新任务
	if job.Status == 1 {
		newEntryID, err := jm.cron.AddFunc(job.CronExpr, jm.makeJobFunc(*job))
		if err != nil {
			return fmt.Errorf("failed to add job %s (id=%d): %w", job.Name, job.ID, err)
		}
		jm.jobRegistry[jobID] = newEntryID
		log.Printf("Reloaded job %s (id=%d) with cron %s", job.Name, job.ID, job.CronExpr)
	} else {
		log.Printf("Job %s (id=%d) is disabled, removed from scheduler", job.Name, job.ID)
	}

	return nil
}

// GetJobStatus 获取任务状态信息
func (jm *JobManager) GetJobStatus(jobID int) (map[string]interface{}, error) {
	job, err := jm.db.GetJobByID(jobID)
	if err != nil {
		return nil, err
	}

	jm.mu.RLock()
	_, scheduled := jm.jobRegistry[jobID]
	jm.mu.RUnlock()

	// 获取执行统计
	stats, err := jm.db.GetJobExecutionStats(jobID, 7) // 最近7天
	if err != nil {
		return nil, err
	}

	// 获取最近执行日志
	logs, err := jm.db.GetJobLogsByJobID(jobID, 10) // 最近10条
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"job":       job,
		"scheduled": scheduled,
		"stats":     stats,
		"logs":      logs,
	}, nil
}
