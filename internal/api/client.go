package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	"github.com/s1/s1-alert-judgment/internal/config"
)

type Client struct {
	cfg    *config.Config
	client *http.Client
}

func NewClient(cfg *config.Config) *Client {
	return &Client{
		cfg: cfg,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// 查询情报API
func (c *Client) QueryIntelligence(ctx context.Context, ip string, port int) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s/intelligence?ip=%s&port=%d", c.cfg.APIs.Intelligence, ip, port)
	return c.doRequest(ctx, url)
}

// 查询安全日志
func (c *Client) QuerySecurityLogs(ctx context.Context, sourceIP, destIP string) (json.RawMessage, error) {
	url := fmt.Sprintf("%s/security-logs?source_ip=%s&dest_ip=%s", c.cfg.APIs.Clickhouse, sourceIP, destIP)
	resp, err := c.doRequest(ctx, url)
	if err != nil {
		return nil, err
	}
	return json.Marshal(resp)
}

// 查询审计日志
func (c *Client) QueryAuditLogs(ctx context.Context, sourceIP string) (json.RawMessage, error) {
	url := fmt.Sprintf("%s/audit-logs?source_ip=%s", c.cfg.APIs.Clickhouse, sourceIP)
	resp, err := c.doRequest(ctx, url)
	if err != nil {
		return nil, err
	}
	return json.Marshal(resp)
}

// 查询数据包规则
func (c *Client) QueryPayloadRules(ctx context.Context, payload string) (map[string]interface{}, error) {
	url := fmt.Sprintf("%s/rules?payload=%s", c.cfg.APIs.PayloadRule, payload)
	return c.doRequest(ctx, url)
}

// 公共的HTTP请求方法
func (c *Client) doRequest(ctx context.Context, url string) (map[string]interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("api error: status %d", resp.StatusCode)
	}

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	return result, nil
}
