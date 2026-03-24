package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/s1/s1-alert-judgment/internal/model"
	"github.com/s1/s1-alert-judgment/internal/service"
)

type AlertHandler struct {
	judgmentService *service.JudgmentService
}

func NewAlertHandler(judgmentService *service.JudgmentService) *AlertHandler {
	return &AlertHandler{
		judgmentService: judgmentService,
	}
}

// 获取告警列表
func (ah *AlertHandler) ListAlerts(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 解析查询参数
	page := 1
	pageSize := 20
	alertType := r.URL.Query().Get("type")
	label := r.URL.Query().Get("label")

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil {
			page = p
		}
	}

	if sizeStr := r.URL.Query().Get("page_size"); sizeStr != "" {
		if size, err := strconv.Atoi(sizeStr); err == nil {
			pageSize = size
		}
	}

	// 获取所有研判
	allJudgments := ah.judgmentService.GetAllJudgments()

	// 过滤
	var filteredJudgments []model.Judgment
	for _, j := range allJudgments {
		// 按标签过滤
		if label != "" {
			if labelInt, err := strconv.Atoi(label); err == nil && j.Label != labelInt {
				continue
			}
		}
		filteredJudgments = append(filteredJudgments, j)
	}

	// 分页
	startIdx := (page - 1) * pageSize
	endIdx := startIdx + pageSize
	if endIdx > len(filteredJudgments) {
		endIdx = len(filteredJudgments)
	}

	judgments := filteredJudgments[startIdx:endIdx]

	response := map[string]interface{}{
		"data":       judgments,
		"page":       page,
		"page_size":  pageSize,
		"total":      len(filteredJudgments),
		"alert_type": alertType,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 获取告警详情
func (ah *AlertHandler) GetAlertDetail(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	judgmentID := r.URL.Query().Get("judgment_id")
	if judgmentID == "" {
		http.Error(w, "judgment_id is required", http.StatusBadRequest)
		return
	}

	judgment := ah.judgmentService.GetJudgment(judgmentID)
	if judgment == nil {
		http.Error(w, "judgment not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(judgment)
}
