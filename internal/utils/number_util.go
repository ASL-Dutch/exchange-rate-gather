package utils

import (
	"strconv"
	"strings"
)

// EuropeanToFloat64 将欧洲数字书写格式转为 float64。
// 仅支持欧洲格式，其他格式不支持。
// 欧洲格式：千分位为 .，小数为 ,。
// 含逗号时：先去掉千分位点，再把小数逗号换成点，如 "1.406,43" -> 1406.43。
// 不含逗号时：点仅作千分位，去掉点后解析，如 "1406.43" -> 140643，"1.406" -> 1406。
func EuropeanToFloat64(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, strconv.ErrSyntax
	}
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")  // 千分位
		s = strings.ReplaceAll(s, ",", ".") // 小数位
	} else {
		s = strings.ReplaceAll(s, ".", "") // 仅千分位，无小数
	}
	return strconv.ParseFloat(s, 64)
}

// EuropeanToFloat64OrZero 与 EuropeanToFloat64 相同，解析失败时返回 0（便于在只读展示场景使用）。
func EuropeanToFloat64OrZero(s string) float64 {
	v, _ := EuropeanToFloat64(s)
	return v
}
