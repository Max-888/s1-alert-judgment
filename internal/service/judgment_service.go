package service
// 研判服务
import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/s1/s1-alert-judgment/internal/config"
	"github.com/s1/s1-alert-judgment/internal/model"
)

type JudgmentService struct {
	ruleService       *RuleService
	evidenceService   *EvidenceService
	cfg               *config.Config
	judgments         map[string]*model.Judgment
}

func NewJudgmentService(rs *RuleService, es *EvidenceService, cfg *config.Config) *JudgmentService {
	return &JudgmentService{
		ruleService:     rs,
		evidenceService: es,
		cfg:             cfg,
		judgments:       make(map[string]*model.Judgment),
	}
}

// 执行研判
func (js *JudgmentService) ExecuteJudgment(ctx context.Context, alert model.Alert) (*model.Judgment, error) {
	
}
