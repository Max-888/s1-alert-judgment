package handler

import (
	"encoding/json"
	"io/ioutil"
	"net/http"

	"github.com/s1/s1-alert-judgment/internal/model"
	"github.com/s1/s1-alert-judgment/internal/service"
)

type RuleHandler struct {
	ruleService *service.RuleService
}

func NewRuleHandler(ruleService *service.RuleService) *RuleHandler {
	return &RuleHandler{
		ruleService: ruleService,
	}
}

// 获取规则列表
func (rh *RuleHandler) ListRules(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 获取查询参数
	alertType := r.URL.Query().Get("type")

	var rules []model.Rule
	if alertType != "" {
		rules = rh.ruleService.GetRulesByType(alertType)
	} else {
		rules = rh.ruleService.GetAllRules()
	}

	response := map[string]interface{}{
		"data":  rules,
		"total": len(rules),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// 更新规则
func (rh *RuleHandler) UpdateRule(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	var rule model.Rule
	if err := json.Unmarshal(body, &rule); err != nil {
		http.Error(w, "Failed to parse rule", http.StatusBadRequest)
		return
	}

	if err := rh.ruleService.UpdateRule(rule); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Rule updated successfully",
		"rule":    rule,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
