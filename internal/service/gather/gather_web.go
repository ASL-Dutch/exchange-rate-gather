package gather

import (
	"exchange-rate-gather/internal/config"
	"exchange-rate-gather/internal/model"
	"exchange-rate-gather/internal/utils"
	"log"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// GatherFromWeb 从 Web 页面抓取指定年月的汇率（与 config exchange-rate-gather.web 对应）
// 页面两列：1 euro = vreemde valuta / 1 vreemde valuta = euro；当前 selector 只取前者，反向用 1/rate。
func GatherFromWeb(year, month string) ([]model.ExchangeRate, error) {
	cfg := config.GetExchangeRateGatherWebConfig()

	tpl := cfg.URL
	url := strings.ReplaceAll(tpl, "{YEAR}", year)
	url = strings.ReplaceAll(url, "{MONTH}", month)

	log.Println("Downloading HTML from:", url)
	htmlStr, err := utils.DownloadHtml(url)
	if err != nil {
		log.Println("Error downloading HTML:", err)
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlStr))
	if err != nil {
		log.Println("Error parsing HTML:", err)
		return nil, err
	}
	validMonth := FormatValidMonth(year, month)
	var info []model.ExchangeRate

	tableTrsSelector := cfg.Selectors.TableTrsSelector
	dstDescSelector := cfg.Selectors.DstDescSelector
	dstSelector := cfg.Selectors.DstSelector
	rateSelector := cfg.Selectors.RateSelector

	doc.Find(tableTrsSelector).Each(func(i int, s *goquery.Selection) {
		currencyDst := strings.Trim(s.Find(dstSelector).Text(), " \n\r\t")
		currencyDstDes := strings.Trim(s.Find(dstDescSelector).Text(), " \n\r\t")
		rateStr := strings.Trim(s.Find(rateSelector).Text(), " \n\r\t")
		eurToX, err := utils.EuropeanToFloat64(rateStr)
		if err != nil {
			log.Println("Error parsing rate:", err)
			return
		}
		xToEur, ok := InverseOf(eurToX)
		if !ok {
			log.Println("skip zero rate:", currencyDst)
			return
		}
		info = append(info, EurBidirectional(currencyDst, currencyDstDes, validMonth, eurToX, xToEur)...)
	})
	return info, nil
}
