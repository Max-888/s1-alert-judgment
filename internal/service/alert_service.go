package service

import (
	"context"
	"encoding/json"
	"log"

	"github.com/apache/pulsar-client-go/pulsar"
	"github.com/s1/s1-alert-judgment/internal/config"
	"github.com/s1/s1-alert-judgment/internal/model"
	"github.com/s1/s1-alert-judgment/internal/storage"
)

type AlertService struct {
	pulsarClient     *storage.PulsarClient
	judgmentService  *JudgmentService
	cfg              *config.Config
}

func NewAlertService(pulsarClient *storage.PulsarClient, judgmentService *JudgmentService, cfg *config.Config) *AlertService {
	return &AlertService{
		pulsarClient:    pulsarClient,
		judgmentService: judgmentService,
		cfg:             cfg,
	}
}

// 消费Pulsar中的告警
func (as *AlertService) ConsumeAlerts(ctx context.Context) error {
	consumer, err := as.pulsarClient.CreateConsumer(as.cfg.Pulsar.Topic)
	if err != nil {
		return err
	}

	log.Printf("Start consuming alerts from topic: %s", as.cfg.Pulsar.Topic)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			// 接收消息
			msg, err := as.pulsarClient.Receive(ctx)
			if err != nil {
				log.Printf("Failed to receive message: %v", err)
				continue
			}

			// 处理消息
			go as.processAlert(ctx, msg)
		}
	}
}

// 处理单个告警
func (as *AlertService) processAlert(ctx context.Context, msg pulsar.Message) {
	defer func() {
		as.pulsarClient.Ack(msg)
	}()

	// 解析告警消息
	var alert model.Alert
	if err := json.Unmarshal(msg.Payload(), &alert); err != nil {
		log.Printf("Failed to unmarshal alert: %v", err)
		return
	}

	log.Printf("Processing alert: %s (type: %s)", alert.AlertID, alert.AlertType)

	// 执行研判
	judgment, err := as.judgmentService.ExecuteJudgment(ctx, alert)
	if err != nil {
		log.Printf("Failed to execute judgment for alert %s: %v", alert.AlertID, err)
		return
	}

	// 如果通过门禁，可以发送给客户
	if judgment.CanBeReached {
		log.Printf("Alert %s can be reached (label: %d, confidence: %.2f)",
			alert.AlertID, judgment.Label, judgment.Confidence)
		// TODO: 发送给客户的逻辑
	} else {
		log.Printf("Alert %s cannot reach (label: %d, need more evidence)",
			alert.AlertID, judgment.Label)
		// TODO: 继续收集举证的逻辑
	}
}
