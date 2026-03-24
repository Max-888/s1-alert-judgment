package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/s1/s1-alert-judgment/internal/config"
	"github.com/s1/s1-alert-judgment/internal/handler"
	"github.com/s1/s1-alert-judgment/internal/service"
	"github.com/s1/s1-alert-judgment/internal/storage"
)

func main() {
	// 1. 加载配置
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. 初始化依赖
	ctx := context.Background()

	// Redis 连接
	redisClient, err := storage.NewRedisClient(cfg.Redis.Addr)
	if err != nil {
		log.Fatalf("Failed to connect redis: %v", err)
	}
	defer redisClient.Close()

	// Pulsar 连接
	pulsarClient, err := storage.NewPulsarClient(cfg.Pulsar.URL)
	if err != nil {
		log.Fatalf("Failed to connect pulsar: %v", err)
	}
	defer pulsarClient.Close()

	// 3. 初始化服务
	cacheService := service.NewCacheService(redisClient)
	ruleService := service.NewRuleService(cfg)
	evidenceService := service.NewEvidenceService(cfg, cacheService)
	judgmentService := service.NewJudgmentService(ruleService, evidenceService, cfg)

	// 4. 启动告警消费服务
	alertService := service.NewAlertService(pulsarClient, judgmentService, cfg)
	go func() {
		if err := alertService.ConsumeAlerts(ctx); err != nil {
			log.Printf("Alert service error: %v", err)
		}
	}()

	// 5. 初始化 HTTP 处理器
	alertHandler := handler.NewAlertHandler(judgmentService)
	ruleHandler := handler.NewRuleHandler(ruleService)
	judgmentHandler := handler.NewJudgmentHandler(judgmentService)

	// 6. 设置 HTTP 路由
	setupRoutes(alertHandler, ruleHandler, judgmentHandler)

	// 7. 启动 HTTP 服务器
	srv := &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Server.Port),
	}

	go func() {
		log.Printf("Server starting on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	// 8. 优雅关闭
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped")
}

func setupRoutes(alertHandler *handler.AlertHandler, ruleHandler *handler.RuleHandler, judgmentHandler *handler.JudgmentHandler) {
	// API 路由
	http.HandleFunc("/api/alerts", alertHandler.ListAlerts)
	http.HandleFunc("/api/alerts/detail", alertHandler.GetAlertDetail)
	http.HandleFunc("/api/rules", ruleHandler.ListRules)
	http.HandleFunc("/api/rules/update", ruleHandler.UpdateRule)
	http.HandleFunc("/api/judgment/list", judgmentHandler.ListJudgments)

	// 静态文件和页面
	http.HandleFunc("/", serveIndex)
	http.HandleFunc("/alerts", serveAlertList)
	http.HandleFunc("/alert-detail", serveAlertDetail)
	http.HandleFunc("/rules", serveRules)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))
}

func serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/index.html")
}

func serveAlertList(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/alert_list.html")
}

func serveAlertDetail(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/alert_detail.html")
}

func serveRules(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/rules.html")
}
