// Package dingtalk 钉钉自定义群机器人客户端薄封装。
// 底层使用 github.com/CatchZeng/dingtalk，便于其它模块依赖本包发送告警。
package dingtalk

import (
	"net/url"
	"strings"

	catchding "github.com/CatchZeng/dingtalk/pkg/dingtalk"
)

// Config 机器人配置。WebhookURL 为空时 Send* 为 no-op。
type Config struct {
	WebhookURL string // 完整 webhook，或仅 access_token
	Secret     string // 加签密钥；空则不加签
}

// Client 可复用的钉钉机器人客户端。
type Client struct {
	inner   *catchding.Client
	enabled bool
}

// New 根据配置创建客户端。webhook/token 为空时返回禁用客户端（Send 不报错）。
func New(cfg Config) *Client {
	token := accessTokenFrom(cfg.WebhookURL)
	if token == "" {
		return &Client{enabled: false}
	}
	return &Client{
		inner:   catchding.NewClient(token, cfg.Secret),
		enabled: true,
	}
}

// Enabled 是否已配置有效 webhook。
func (c *Client) Enabled() bool {
	return c != nil && c.enabled && c.inner != nil
}

// SendText 发送文本消息。
func (c *Client) SendText(content string) error {
	if !c.Enabled() {
		return nil
	}
	msg := catchding.NewTextMessage().SetContent(content)
	_, _, err := c.inner.Send(msg)
	return err
}

// SendMarkdown 发送 Markdown 消息。
func (c *Client) SendMarkdown(title, text string) error {
	if !c.Enabled() {
		return nil
	}
	msg := catchding.NewMarkdownMessage().SetMarkdown(title, text)
	_, _, err := c.inner.Send(msg)
	return err
}

// accessTokenFrom 从完整 webhook URL 或裸 token 中取出 access_token。
func accessTokenFrom(webhookOrToken string) string {
	s := strings.TrimSpace(webhookOrToken)
	if s == "" {
		return ""
	}
	if !strings.Contains(s, "://") && !strings.Contains(s, "access_token=") {
		return s
	}
	u, err := url.Parse(s)
	if err != nil {
		return ""
	}
	return u.Query().Get("access_token")
}
