package notify

import (
	"bytes"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/config"
	"github.com/JokerLiAnother/exchange-rate-gather/pkg/dingtalk"
	"log"
	"sync"
	"text/template"
	"time"
)

var (
	clientOnce sync.Once
	client     *dingtalk.Client
)

func getClient() *dingtalk.Client {
	clientOnce.Do(func() {
		cfg := config.GetDingTalk()
		if !cfg.Enabled {
			client = dingtalk.New(dingtalk.Config{})
			return
		}
		client = dingtalk.New(dingtalk.Config{
			WebhookURL: cfg.WebhookURL,
			Secret:     cfg.Secret,
		})
	})
	return client
}

// ApiFallbackData 渲染 api-fallback 模板用的字段。
type ApiFallbackData struct {
	Env    string
	Year   string
	Month  string
	APIURL string
	Error  string
	Time   string
}

// NotifyApiFallback API 失败降级 Web 时通知开发人员；发送失败只打日志。
func NotifyApiFallback(year, month, apiURL string, apiErr error) {
	cfg := config.GetDingTalk()
	if !cfg.Enabled {
		return
	}
	errStr := ""
	if apiErr != nil {
		errStr = apiErr.Error()
	}
	data := ApiFallbackData{
		Env:    config.GetEnv(),
		Year:   year,
		Month:  month,
		APIURL: apiURL,
		Error:  errStr,
		Time:   time.Now().Format(time.RFC3339),
	}
	body, err := renderTemplate(cfg.Templates.ApiFallback, data)
	if err != nil {
		log.Println("dingtalk render api-fallback template:", err)
		body = "汇率采集 API 失败，已降级 Web\n" + errStr
	}
	if err := getClient().SendMarkdown("汇率采集 API 失败", body); err != nil {
		log.Println("dingtalk send failed:", err)
	}
}

func renderTemplate(tpl string, data any) (string, error) {
	if tpl == "" {
		tpl = defaultApiFallbackTemplate
	}
	t, err := template.New("dingtalk").Parse(tpl)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

const defaultApiFallbackTemplate = `### 汇率采集(exchange-rate-gather) ` + "`{{.Env}}`" + ` API 失败，已降级 Web 采集
- 月份: {{.Year}}-{{.Month}}
- API: {{.APIURL}}
- 错误: {{.Error}}
- 时间: {{.Time}}
`
