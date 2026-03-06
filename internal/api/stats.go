package api

import (
	"encoding/json"
	"net/http"
)

// handleStats 获取统计数据
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	// 获取所有任务
	jobs, err := s.db.GetAllJobs()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 计算任务统计
	totalJobs := len(jobs)
	activeJobs := 0
	for _, job := range jobs {
		if job.Status == 1 {
			activeJobs++
		}
	}

	// 获取最近执行日志统计
	recentLogs, err := s.db.GetRecentJobLogs(100)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 计算执行统计
	successCount := 0
	failedCount := 0
	for _, log := range recentLogs {
		switch log.Status {
		case "success":
			successCount++
		case "failed", "timeout":
			failedCount++
		}
	}

	// 构建响应
	stats := map[string]interface{}{
		"jobs": map[string]int{
			"total":   totalJobs,
			"active":  activeJobs,
			"enabled": activeJobs,
			"disabled": totalJobs - activeJobs,
		},
		"recent_execution": map[string]int{
			"success": successCount,
			"failed":  failedCount,
			"total":   len(recentLogs),
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
