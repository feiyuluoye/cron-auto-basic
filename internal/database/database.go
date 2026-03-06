package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// DB 数据库包装器
type DB struct {
	*sql.DB
}

// Job 数据库中的任务记录
type Job struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CronExpr  string    `json:"cron_expr"`
	Status    int       `json:"status"` // 1启用 0禁用
	TaskData  string    `json:"task_data"`
	Version   int       `json:"version"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Initialize 初始化SQLite数据库
func Initialize(dbPath string) (*DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 设置连接池参数
	db.SetMaxOpenConns(10) // SQLite写操作需要串行化
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// 启用外键约束
	if _, err := db.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	// 设置WAL模式提高并发性能
	if _, err := db.Exec("PRAGMA journal_mode = WAL"); err != nil {
		log.Printf("Warning: failed to enable WAL mode: %v", err)
	}

	// 创建表
	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return &DB{db}, nil
}

// createTables 创建必要的表
func createTables(db *sql.DB) error {
	// 任务表
	jobTableSQL := `
	CREATE TABLE IF NOT EXISTS cron_jobs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		cron_expr TEXT NOT NULL,
		status INTEGER NOT NULL DEFAULT 1,
		task_data TEXT,
		version INTEGER NOT NULL DEFAULT 1,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);
	`
	if _, err := db.Exec(jobTableSQL); err != nil {
		return err
	}

	// 任务执行日志表
	jobLogTableSQL := `
	CREATE TABLE IF NOT EXISTS job_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		job_id INTEGER NOT NULL,
		started_at DATETIME NOT NULL,
		finished_at DATETIME,
		duration_ms INTEGER,
		status TEXT NOT NULL, -- 'success', 'failed', 'timeout'
		output TEXT,
		error TEXT,
		FOREIGN KEY (job_id) REFERENCES cron_jobs (id) ON DELETE CASCADE
	);
	`
	if _, err := db.Exec(jobLogTableSQL); err != nil {
		return err
	}

	// 创建索引
	indexes := []string{
		"CREATE INDEX IF NOT EXISTS idx_cron_jobs_status ON cron_jobs(status);",
		"CREATE INDEX IF NOT EXISTS idx_cron_jobs_updated_at ON cron_jobs(updated_at);",
		"CREATE INDEX IF NOT EXISTS idx_job_logs_job_id ON job_logs(job_id);",
		"CREATE INDEX IF NOT EXISTS idx_job_logs_started_at ON job_logs(started_at);",
	}

	for _, idxSQL := range indexes {
		if _, err := db.Exec(idxSQL); err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	return nil
}