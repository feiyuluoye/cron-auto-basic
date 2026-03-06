package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"cron-auto/internal/database"
	"github.com/gorilla/mux"
)

// handleJobs 处理任务列表和创建任务
func (s *Server) handleJobs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// 获取所有任务
		jobs, err := s.db.GetAllJobs()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(jobs)

	case http.MethodPost:
		// 创建新任务
		var job database.Job
		if err := json.NewDecoder(r.Body).Decode(&job); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// 验证必填字段
		if job.Name == "" || job.CronExpr == "" {
			http.Error(w, "Name and cron_expr are required", http.StatusBadRequest)
			return
		}

		// 创建任务
		if err := s.db.CreateJob(&job); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// 重新加载任务
		if err := s.scheduler.ReloadJob(job.ID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(job)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleJob 处理单个任务操作
func (s *Server) handleJob(w http.ResponseWriter, r *http.Request) {
	// 获取任务ID
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		// 获取任务详情
		status, err := s.scheduler.GetJobStatus(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(status)

	case http.MethodPut:
		// 更新任务
		var job database.Job
		if err := json.NewDecoder(r.Body).Decode(&job); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// 设置ID
		job.ID = id

		// 验证必填字段
		if job.Name == "" || job.CronExpr == "" {
			http.Error(w, "Name and cron_expr are required", http.StatusBadRequest)
			return
		}

		// 更新任务
		if err := s.db.UpdateJob(&job); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// 重新加载任务
		if err := s.scheduler.ReloadJob(id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(job)

	case http.MethodDelete:
		// 删除任务
		if err := s.db.DeleteJob(id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// 从调度器移除
		if err := s.scheduler.ReloadJob(id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusNoContent)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleJobStatus 处理任务状态切换
func (s *Server) handleJobStatus(w http.ResponseWriter, r *http.Request) {
	// 获取任务ID
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	// 解析请求体
	var statusUpdate struct {
		Status int `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&statusUpdate); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// 验证状态值
	if statusUpdate.Status != 0 && statusUpdate.Status != 1 {
		http.Error(w, "Status must be 0 (disabled) or 1 (enabled)", http.StatusBadRequest)
		return
	}

	// 获取任务
	job, err := s.db.GetJobByID(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// 更新状态
	job.Status = statusUpdate.Status
	if err := s.db.UpdateJob(job); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 重新加载任务
	if err := s.scheduler.ReloadJob(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(job)
}

// handleJobLogs 获取任务执行日志
func (s *Server) handleJobLogs(w http.ResponseWriter, r *http.Request) {
	// 获取任务ID
	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid job ID", http.StatusBadRequest)
		return
	}

	// 获取限制参数
	limitStr := r.URL.Query().Get("limit")
	limit := 50 // 默认值
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// 获取日志
	logs, err := s.db.GetJobLogsByJobID(id, limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}