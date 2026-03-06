package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cron-auto/internal/api"
	"cron-auto/internal/config"
	"cron-auto/internal/database"
	"cron-auto/internal/scheduler"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化数据库
	db, err := database.Initialize(cfg.Database.Path)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// 初始化示例任务
	initSampleJobs(db)

	// 初始化调度器
	sched := scheduler.New(db)
	if err := sched.Start(); err != nil {
		log.Fatalf("Failed to start scheduler: %v", err)
	}

	// 初始化API服务器
	server := api.NewServer(sched, db)

	// 启动HTTP服务器
	httpServer := &http.Server{
		Addr:         cfg.Server.Address,
		Handler:      server.Router(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 启动服务器
	go func() {
		log.Printf("Server starting on %s", cfg.Server.Address)
		log.Printf("Web UI: http://localhost%s", cfg.Server.Address)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Server shutting down...")

	// 创建关闭上下文
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 关闭HTTP服务器
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	// 关闭调度器
	if err := sched.Shutdown(ctx); err != nil {
		log.Printf("Scheduler shutdown error: %v", err)
	}

	log.Println("Server exited")
}

// initSampleJobs 初始化示例任务
func initSampleJobs(db *database.DB) {
	// 检查是否已有任务
	jobs, err := db.GetAllJobs()
	if err != nil {
		log.Printf("Warning: failed to check existing jobs: %v", err)
		return
	}

	// 如果已有任务，不初始化
	if len(jobs) > 0 {
		log.Printf("Found %d existing jobs, skipping sample initialization", len(jobs))
		return
	}

	log.Println("Initializing sample jobs...")

	// 示例任务配置
	sampleJobs := []struct {
		name     string
		cronExpr string
		taskData string
	}{
		{
			name:     "健康检查-日志任务",
			cronExpr: "*/30 * * * * *", // 每30秒
			taskData: `{"type":"logging","message":"系统运行正常","level":"info"}`,
		},
		{
			name:     "数据生成-UUID",
			cronExpr: "0 */2 * * * *", // 每2分钟
			taskData: `{"type":"data","operation":"generate","format":"uuid"}`,
		},
		{
			name:     "时间戳生成",
			cronExpr: "*/10 * * * * *", // 每10秒
			taskData: `{"type":"data","operation":"generate","format":"timestamp"}`,
		},
		{
			name:     "HTTP健康检查",
			cronExpr: "0 */5 * * * *", // 每5分钟
			taskData: `{"type":"http","url":"https://httpbin.org/get","method":"GET","timeout":10}`,
		},
		{
			name:     "系统状态日志",
			cronExpr: "0 0 * * * *", // 每小时
			taskData: `{"type":"logging","message":"定时系统状态检查","level":"info"}`,
		},
	}

	// 创建示例任务
	for _, sample := range sampleJobs {
		job := &database.Job{
			Name:     sample.name,
			CronExpr: sample.cronExpr,
			TaskData: sample.taskData,
			Status:   1, // 启用
		}

		if err := db.CreateJob(job); err != nil {
			log.Printf("Failed to create sample job '%s': %v", sample.name, err)
		} else {
			log.Printf("Created sample job: %s (id=%d)", sample.name, job.ID)
		}
	}

	log.Println("Sample jobs initialization completed")
}
