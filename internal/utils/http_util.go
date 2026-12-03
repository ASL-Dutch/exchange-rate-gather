package utils

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"time"
)

const httpRetryAttempts = 3

// HttpGet 发起 GET 请求并返回 body；非 2xx 返回错误（便于 API 失效触发降级）。
// 对 connection reset 等瞬时网络错误有限次重试。
func HttpGet(url string) (body string, err error) {
	return HTTPGetWithHeaders(url, nil)
}

// HTTPGetWithHeaders 带自定义 Header 的 GET（如 Web 抓取 User-Agent）。
func HTTPGetWithHeaders(url string, headers http.Header) (string, error) {
	var lastErr error
	for attempt := 1; attempt <= httpRetryAttempts; attempt++ {
		body, err := httpGetOnce(url, headers)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !isTransientNetErr(err) || attempt == httpRetryAttempts {
			return "", err
		}
		log.Printf("http GET transient error, retry %d/%d url=%s err=%v\n", attempt, httpRetryAttempts, url, err)
		time.Sleep(time.Duration(attempt) * 400 * time.Millisecond)
	}
	return "", lastErr
}

func httpGetOnce(url string, headers http.Header) (string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	for k, vals := range headers {
		for _, v := range vals {
			req.Header.Add(k, v)
		}
	}

	client := &http.Client{Timeout: 45 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	body, err := ReadBody(res.Body)
	if err != nil {
		return "", err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("http %d for %s", res.StatusCode, url)
	}
	return body, nil
}

// isTransientNetErr 判断是否值得重试的瞬时网络错误。
func isTransientNetErr(err error) bool {
	if err == nil {
		return false
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	s := strings.ToLower(err.Error())
	for _, needle := range []string{
		"connection reset",
		"connection refused",
		"i/o timeout",
		"tls handshake timeout",
		"unexpected eof",
		"broken pipe",
	} {
		if strings.Contains(s, needle) {
			return true
		}
	}
	return false
}

// ReadBody 读取body
func ReadBody(body io.ReadCloser) (string, error) {
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		return "", err
	}
	return string(bodyBytes), nil
}
