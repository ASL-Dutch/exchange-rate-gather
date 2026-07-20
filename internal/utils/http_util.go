package utils

import (
	"fmt"
	"io"
	"net/http"
)

// HttpGet 发起 GET 请求并返回 body；非 2xx 返回错误（便于 API 失效触发降级）
func HttpGet(url string) (body string, err error) {
	res, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, err = ReadBody(res.Body)
	if err != nil {
		return "", err
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("http %d for %s", res.StatusCode, url)
	}
	return body, nil
}

// ReadBody 读取body
func ReadBody(body io.ReadCloser) (string, error) {
	// 读取body
	bodyBytes, err := io.ReadAll(body)
	if err != nil {
		return "", err
	}
	// 转换为string类型
	bodyString := string(bodyBytes)
	return bodyString, nil
}
