package model

import "time"

// 8个研判标签
const (
	JudgmentDataInsufficient = 0   // 数据不足
	JudgmentFalsePositive    = 10  // 误报
	JudgmentAttackFailed     = 20  // 真实攻击未成功
	JudgmentVulnerability    = 25  // 脆弱性访问
	JudgmentSuspicious       = 30  // 疑似攻击行为
	JudgmentCompromised      = 35  // 主机失陷活动
	JudgmentAttackSuccess    = 40  // 真实攻击成功
	JudgmentMalware          = 50  // 病毒木马活动
)

type Alert struct {
	AlertID      string                 `json:"alert_id"`
	Timestamp    time.Time              `json:"timestamp"`
	AlertType    string                 `json:"alert_type"` // virus_outbound, lateral_movement, webshell
	Severity     string                 `json:"severity"`
	SourceIP     string                 `json:"source_ip"`
	DestIP       string                 `json:"dest_ip"`
	DestPort     int                    `json:"dest_port"`
	Protocol     string                 `json:"protocol"`
	Payload      string                 `json:"payload"`
	RawData      map[string]interface{} `json:"raw_data"`
}

type Evidence struct {
	AlertID       string                 `json:"alert_id"`
	Type          string                 `json:"type"` // intelligence, log, packet, aggregate
	Source        string                 `json:"source"`
	Data          map[string]interface{} `json:"data"`
	Confidence    float64                `json:"confidence"`
	Timestamp     time.Time              `json:"timestamp"`
	Description   string                 `json:"description"`
}

type Rule struct {
	RuleID      string                 `json:"rule_id"`
	AlertType   string                 `json:"alert_type"`
	Conditions  []Condition            `json:"conditions"`
	Action      string                 `json:"action"` // pass, continue_collect, reject
	Judgment    int                    `json:"judgment"`
	Description string                 `json:"description"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	Version     int                    `json:"version"`
}

type Condition struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"` // eq, contains, regex, in, gt, lt
	Value    interface{} `json:"value"`
}

type Judgment struct {
	JudgmentID    string                 `json:"judgment_id"`
	AlertID       string                 `json:"alert_id"`
	Label         int                    `json:"label"` // 0-50
	Confidence    float64                `json:"confidence"`
	Evidence      []Evidence             `json:"evidence"`
	MatchedRules  []string               `json:"matched_rules"`
	CanBeReached  bool                   `json:"can_be_reached"` // 是否通过门禁
	Timestamp     time.Time              `json:"timestamp"`
	ManualReview  string                 `json:"manual_review"`  // 人工审核意见
	RuleVersion   int                    `json:"rule_version"`   // 规则版本
}

type JudgmentRequest struct {
	AlertID string                 `json:"alert_id"`
	Alert   Alert                  `json:"alert"`
}

type JudgmentResponse struct {
	JudgmentID   string     `json:"judgment_id"`
	Label        int        `json:"label"`
	Confidence   float64    `json:"confidence"`
	Evidence     []Evidence `json:"evidence"`
	CanBeReached bool       `json:"can_be_reached"`
	Reason       string     `json:"reason"`
}
