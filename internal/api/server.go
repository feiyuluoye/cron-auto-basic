package api

import (
	"net/http"

	"cron-auto/internal/database"
	"cron-auto/internal/scheduler"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

// Server HTTP服务器
type Server struct {
	scheduler *scheduler.JobManager
	db        *database.DB
}

// NewServer 创建新的服务器实例
func NewServer(scheduler *scheduler.JobManager, db *database.DB) *Server {
	return &Server{
		scheduler: scheduler,
		db:        db,
	}
}

// Router 设置路由
func (s *Server) Router() http.Handler {
	router := mux.NewRouter()

	// API路由
	router.HandleFunc("/api/health", s.handleHealth).Methods("GET")
	router.HandleFunc("/api/jobs", s.handleJobs).Methods("GET", "POST")
	router.HandleFunc("/api/jobs/{id}", s.handleJob).Methods("GET", "PUT", "DELETE")
	router.HandleFunc("/api/jobs/{id}/status", s.handleJobStatus).Methods("PATCH")
	router.HandleFunc("/api/jobs/{id}/logs", s.handleJobLogs).Methods("GET")
	router.HandleFunc("/api/logs", s.handleRecentLogs).Methods("GET")
	router.HandleFunc("/api/stats", s.handleStats).Methods("GET")

	// WebSocket路由
	router.HandleFunc("/ws", s.handleWebSocket)

	// 静态文件服务
	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./web/static/"))))
	router.HandleFunc("/", s.handleIndex)

	// 设置CORS
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	return c.Handler(router)
}

// handleHealth 健康检查
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"ok"}`))
}

// handleIndex 返回首页
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "./web/index.html")
}
