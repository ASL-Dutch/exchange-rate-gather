package gather

import (
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/JokerLiAnother/exchange-rate-gather/internal/config"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/model"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/utils"

	"github.com/PuerkitoBio/goquery"
)

var currencyCodeRe = regexp.MustCompile(`^[A-Za-z]{3}$`)

// 页面现行列：Valuta | Muntcode | Bron(常空) | 1 euro=外币 | 1 外币=euro | ...
const (
	defaultTableTrsSelector = ".wp-block-table > table tr"
	defaultDstSelector      = "td:nth-child(2)"
	defaultRateSelector     = "td:nth-child(4)"
)

// GatherFromWeb 从 Web 页面抓取指定年月的汇率（与 config exchange-rate-gather.web 对应）
// 取「1 euro = vreemde valuta」列，反向用 1/rate。
func GatherFromWeb(year, month string) ([]model.ExchangeRate, error) {
	cfg := config.GetExchangeRateGatherWebConfig()

	tpl := cfg.URL
	url := strings.ReplaceAll(tpl, "{YEAR}", year)
	url = strings.ReplaceAll(url, "{MONTH}", month)

	tableTrs := firstNonEmpty(cfg.Selectors.TableTrsSelector, defaultTableTrsSelector)
	dstSel := firstNonEmpty(cfg.Selectors.DstSelector, defaultDstSelector)
	rateSel := firstNonEmpty(cfg.Selectors.RateSelector, defaultRateSelector)

	log.Printf("Gather web: url=%s selectors table=%q dst=%q rate=%q\n", url, tableTrs, dstSel, rateSel)
	htmlStr, err := utils.DownloadHtml(url)
	if err != nil {
		log.Println("Error downloading HTML:", err)
		return nil, err
	}
	log.Printf("Gather web: downloaded html bytes=%d\n", len(htmlStr))

	rates, err := parseExchangeRatesFromHTML(htmlStr, year, month, tableTrs, dstSel, rateSel)
	if err != nil {
		log.Println("Gather web parse failed:", err)
		return nil, err
	}
	log.Printf("Gather web: parsed %d rate rows (bidirectional pairs)\n", len(rates))
	return rates, nil
}

// parseExchangeRatesFromHTML 按选择器解析页面表格；0 条有效汇率时返回错误（避免选择器失效静默空跑）。
func parseExchangeRatesFromHTML(html, year, month, tableTrsSelector, dstSelector, rateSelector string) ([]model.ExchangeRate, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("parse html: %w", err)
	}
	validMonth := FormatValidMonth(year, month)
	var info []model.ExchangeRate

	matched := 0
	skippedHeaderOrEmpty := 0
	skippedEmptyRateWithCode := 0
	skippedParse := 0
	var sampleEmptyRateCurrency string

	doc.Find(tableTrsSelector).Each(func(i int, s *goquery.Selection) {
		matched++
		currencyDst := strings.TrimSpace(s.Find(dstSelector).Text())
		rateStr := strings.TrimSpace(s.Find(rateSelector).Text())

		if !currencyCodeRe.MatchString(currencyDst) {
			skippedHeaderOrEmpty++
			return
		}
		if rateStr == "" {
			skippedEmptyRateWithCode++
			if sampleEmptyRateCurrency == "" {
				sampleEmptyRateCurrency = strings.ToUpper(currencyDst)
			}
			log.Printf("web skip row: currency=%q rate empty (selector %q); check rate-selector — Bron column is often td:nth-child(3), rate is td:nth-child(4)\n",
				currencyDst, rateSelector)
			return
		}

		currencyDst = strings.ToUpper(currencyDst)
		eurToX, err := utils.EuropeanToFloat64(rateStr)
		if err != nil {
			skippedParse++
			log.Printf("web skip row %s: parse rate %q: %v\n", currencyDst, rateStr, err)
			return
		}
		xToEur, ok := InverseOf(eurToX)
		if !ok {
			skippedParse++
			log.Println("web skip zero rate:", currencyDst)
			return
		}
		info = append(info, EurBidirectional(currencyDst, validMonth, eurToX, xToEur)...)
	})

	if len(info) == 0 {
		err := fmt.Errorf(
			"web parse got 0 rates (matched=%d header/empty=%d empty-rate-with-code=%d parse-skip=%d); selectors table=%q dst=%q rate=%q",
			matched, skippedHeaderOrEmpty, skippedEmptyRateWithCode, skippedParse,
			tableTrsSelector, dstSelector, rateSelector,
		)
		if skippedEmptyRateWithCode > 0 {
			err = fmt.Errorf("%w; sample currency with empty rate=%q (likely wrong rate-selector, e.g. hitting Bron at td:nth-child(3))",
				err, sampleEmptyRateCurrency)
		}
		return nil, err
	}
	return info, nil
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
