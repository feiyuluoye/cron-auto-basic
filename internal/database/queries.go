package database

import (
	"database/sql"
	"fmt"
	"time"
)

// GetAllJobs 获取所有任务
func (db *DB) GetAllJobs() ([]Job, error) {
	rows, err := db.Query(`
		SELECT id, name, cron_expr, status, task_data, version, updated_at 
		FROM cron_jobs 
		ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query jobs: %w", err)
	}
	defer rows.Close()

	var jobs []Job
	for rows.Next() {
		var job Job
		err := rows.Scan(
			&job.ID, &job.Name, &job.CronExpr, &job.Status,
			&job.TaskData, &job.Version, &job.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job: %w", err)
		}
		jobs = append(jobs, job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating jobs: %w", err)
	}

	return jobs, nil
}

// GetActiveJobs 获取所有启用的任务
func (db *DB) GetActiveJobs() ([]Job, error) {
	rows, err := db.Query(`
		SELECT id, name, cron_expr, status, task_data, version, updated_at 
		FROM cron_jobs 
		WHERE status = 1 
		ORDER BY id
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query active jobs: %w", err)
	}
	defer rows.Close()

	var jobs []Job
	for rows.Next() {
		var job Job
		err := rows.Scan(
			&job.ID, &job.Name, &job.CronExpr, &job.Status,
			&job.TaskData, &job.Version, &job.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job: %w", err)
		}
		jobs = append(jobs, job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating active jobs: %w", err)
	}

	return jobs, nil
}

// GetJobByID 根据ID获取任务
func (db *DB) GetJobByID(id int) (*Job, error) {
	var job Job
	err := db.QueryRow(`
		SELECT id, name, cron_expr, status, task_data, version, updated_at 
		FROM cron_jobs 
		WHERE id = ?
	`, id).Scan(
		&job.ID, &job.Name, &job.CronExpr, &job.Status,
		&job.TaskData, &job.Version, &job.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("job with id %d not found", id)
		}
		return nil, fmt.Errorf("failed to query job: %w", err)
	}

	return &job, nil
}

// GetJobByName 根据名称获取任务
func (db *DB) GetJobByName(name string) (*Job, error) {
	var job Job
	err := db.QueryRow(`
		SELECT id, name, cron_expr, status, task_data, version, updated_at 
		FROM cron_jobs 
		WHERE name = ?
	`, name).Scan(
		&job.ID, &job.Name, &job.CronExpr, &job.Status,
		&job.TaskData, &job.Version, &job.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("job with name %s not found", name)
		}
		return nil, fmt.Errorf("failed to query job: %w", err)
	}

	return &job, nil
}

// CreateJob 创建新任务
func (db *DB) CreateJob(job *Job) error {
	result, err := db.Exec(`
		INSERT INTO cron_jobs (name, cron_expr, status, task_data) 
		VALUES (?, ?, ?, ?)
	`, job.Name, job.CronExpr, job.Status, job.TaskData)
	if err != nil {
		return fmt.Errorf("failed to create job: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}

	job.ID = int(id)
	return nil
}

// UpdateJob 更新任务
func (db *DB) UpdateJob(job *Job) error {
	result, err := db.Exec(`
		UPDATE cron_jobs 
		SET name = ?, cron_expr = ?, status = ?, task_data = ?, version = version + 1, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ?
	`, job.Name, job.CronExpr, job.Status, job.TaskData, job.ID)
	if err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("job with id %d not found", job.ID)
	}

	return nil
}

// DeleteJob 删除任务
func (db *DB) DeleteJob(id int) error {
	result, err := db.Exec("DELETE FROM cron_jobs WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete job: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("job with id %d not found", id)
	}

	return nil
}

// GetChangedJobs 获取自指定时间以来有变更的任务
func (db *DB) GetChangedJobs(since time.Time) ([]Job, error) {
	rows, err := db.Query(`
		SELECT id, name, cron_expr, status, task_data, version, updated_at 
		FROM cron_jobs 
		WHERE updated_at > ? 
		ORDER BY updated_at
	`, since)
	if err != nil {
		return nil, fmt.Errorf("failed to query changed jobs: %w", err)
	}
	defer rows.Close()

	var jobs []Job
	for rows.Next() {
		var job Job
		err := rows.Scan(
			&job.ID, &job.Name, &job.CronExpr, &job.Status,
			&job.TaskData, &job.Version, &job.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan job: %w", err)
		}
		jobs = append(jobs, job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating changed jobs: %w", err)
	}

	return jobs, nil
}
