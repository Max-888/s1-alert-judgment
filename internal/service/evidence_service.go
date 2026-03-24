package service

import (
	"context"
	"encoding/json"
	"log"
	"time"

	jsoniter "github.com/json-iterator/go"
	"github.com/s1/s1-alert-judgment/internal/api"
	"github.com/s1/s1-alert-judgment/internal/config"
	"github.com/s1/s1-alert-judgment/internal/model"
)

type EvidenceService struct {
	cfg          *config.Config
	cache        *CacheService
	apiClient    *api.Client
}

func NewEvidenceService(cfg *config.Config, cache *CacheService) *EvidenceService {
	apiClient := api.NewClient(cfg)
	return &EvidenceService{
		cfg:       cfg,
		cache:     cache,
		apiClient: apiClient,
	}
}

// 收集告警的举证信息
func (es *EvidenceService) CollectEvidence(ctx context.Context, alert model.Alert) ([]model.Evidence, error) {
	var allEvidence []model.Evidence

	

	return allEvidence, nil
}

