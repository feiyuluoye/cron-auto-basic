package api

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// handleRecentLogs 获取最近执行日志
func (s *Server) handleRecentLogs(w http.ResponseWriter, r *http.Request) {
	// 获取限制参数
	limitStr := r.URL.Query().Get("limit")
	limit := 50 // 默认值
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	// 获取日志
	logs, err := s.db.GetRecentJobLogs(limit)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(logs)
}
