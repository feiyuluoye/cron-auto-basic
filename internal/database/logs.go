package database

import (
	"fmt"
	"time"
)

// JobLog 任务执行日志
type JobLog struct {
	ID          int       `json:"id"`
	JobID       int       `json:"job_id"`
	StartedAt   time.Time `json:"started_at"`
	FinishedAt  *time.Time `json:"finished_at"`
	DurationMs  *int      `json:"duration_ms"`
	Status      string    `json:"status"` // 'success', 'failed', 'timeout'
	Output      string    `json:"output"`
	Error       string    `json:"error"`
}

// CreateJobLog 创建新的任务执行日志
func (db *DB) CreateJobLog(log *JobLog) error {
	result, err := db.Exec(`
		INSERT INTO job_logs (job_id, started_at, finished_at, duration_ms, status, output, error) 
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, log.JobID, log.StartedAt, log.FinishedAt, log.DurationMs, log.Status, log.Output, log.Error)
	if err != nil {
		return fmt.Errorf("failed to create job log: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	log.ID = int(id)
	return nil
}

// GetJobLogsByJobID 获取指定任务的执行日志
func (db *DB) GetJobLogsByJobID(jobID int, limit int) ([]JobLog, error) {
	rows, err := db.Query(`
		SELECT id, job_id, started_at, finished_at, duration_ms, status, output, error 
		FROM job_logs 
		WHERE job_id = ? 
		ORDER BY started_at DESC 
		LIMIT ?
	`, jobID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query job logs: %w", err)
	}
	defer rows.Close()

	var logs []JobLog
	for rows.Next() {
		var log JobLog
		err := rows.Scan(
			&log.ID, &log.JobID, &log.StartedAt, &log.FinishedAt, 
			&log.DurationMs, &log.Status, &log.Output, &log.Error,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job log: %w", err)
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating job logs: %w", err)
	}

	return logs, nil
}

// GetRecentJobLogs 获取最近的所有任务执行日志
func (db *DB) GetRecentJobLogs(limit int) ([]JobLog, error) {
	rows, err := db.Query(`
		SELECT id, job_id, started_at, finished_at, duration_ms, status, output, error 
		FROM job_logs 
		ORDER BY started_at DESC 
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent job logs: %w", err)
	}
	defer rows.Close()

	var logs []JobLog
	for rows.Next() {
		var log JobLog
		err := rows.Scan(
			&log.ID, &log.JobID, &log.StartedAt, &log.FinishedAt, 
			&log.DurationMs, &log.Status, &log.Output, &log.Error,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job log: %w", err)
		}
		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating job logs: %w", err)
	}

	return logs, nil
}

// CleanOldLogs 清理旧日志，保留指定天数内的日志
func (db *DB) CleanOldLogs(days int) error {
	result, err := db.Exec(`
		DELETE FROM job_logs 
		WHERE started_at < datetime('now', '-' || ? || ' days')
	`, days)
	if err != nil {
		return fmt.Errorf("failed to clean old logs: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected > 0 {
		fmt.Printf("Cleaned %d old job log entries\n", rowsAffected)
	}

	return nil
}

// GetJobExecutionStats 获取任务执行统计信息
func (db *DB) GetJobExecutionStats(jobID int, days int) (map[string]int, error) {
	rows, err := db.Query(`
		SELECT status, COUNT(*) 
		FROM job_logs 
		WHERE job_id = ? AND started_at > datetime('now', '-' || ? || ' days')
		GROUP BY status
	`, jobID, days)
	if err != nil {
		return nil, fmt.Errorf("failed to query job execution stats: %w", err)
	}
	defer rows.Close()

	stats := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, fmt.Errorf("failed to scan job execution stats: %w", err)
		}
		stats[status] = count
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating job execution stats: %w", err)
	}

	return stats, nil
}