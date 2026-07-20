package service

import (
	"github.com/JokerLiAnother/exchange-rate-gather/internal/config"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/model"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/notify"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/service/gather"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// saveRatesToDb 将汇率列表写入数据库；已存在则更新 description/rate（便于重新采集修复）
func saveRatesToDb(rates []model.ExchangeRate) {
	for _, rate := range rates {
		// 表字段 rate DECIMAL(10,6)：整数部分最多 4 位，超出则跳过（如 EUR→VND≈30484）
		if !rateFitsDecimal10_6(rate.Rate) {
			log.Printf("skip save %s→%s rate=%v: exceeds DECIMAL(10,6); consider ALTER to DECIMAL(16,8)\n",
				rate.CurrencySrc, rate.CurrencyDst, rate.Rate)
			continue
		}
		var count int
		err := config.DB.Get(&count, model.QueryExchangeRateExists, rate.CurrencySrc, rate.CurrencyDst, rate.ValidMonth)
		if err != nil {
			log.Println("Query exchange rate error: ", err)
			continue
		}
		if count > 0 {
			_, err = config.DB.NamedExec(model.UpdateExchangeRate, rate)
			if err != nil {
				log.Println("Update exchange rate error: ", err)
				continue
			}
			log.Println("Updated exchange rate: ", rate)
		} else {
			_, err = config.DB.NamedExec(model.InsertExchangeRate, rate)
			if err != nil {
				log.Println("Save exchange rate error: ", err)
				continue
			}
			log.Println("Inserted exchange rate: ", rate)
		}
	}
}

func rateFitsDecimal10_6(rate float64) bool {
	return rate > -10000 && rate < 10000
}

// GatherExchangeRatesAndSave 采集并落库。source=web 仅 Web；否则优先 API，失败则钉钉告警并降级 Web。
func GatherExchangeRatesAndSave(year, month string) {
	rates, err := gatherRates(year, month, true)
	if err != nil {
		log.Println("Gather exchange rates error: ", err)
		return
	}
	saveRatesToDb(rates)
}

// GatherExchangeRatesAndSaveCurrent 使用当前年月采集并落库
func GatherExchangeRatesAndSaveCurrent() {
	now := time.Now()
	GatherExchangeRatesAndSave(now.Format("2006"), now.Format("01"))
}

// GetRates 命令行查询汇率（与采集相同优先级：api→web，但不发钉钉）
func GetRates(year, month string) ([]model.ExchangeRate, error) {
	return gatherRates(year, month, false)
}

// gatherRates 按 source 拉取汇率。notifyOnApiFail 为 true 时 API 失败会发钉钉。
func gatherRates(year, month string, notifyOnApiFail bool) ([]model.ExchangeRate, error) {
	source := strings.ToLower(strings.TrimSpace(config.GetExchangeRateGatherSource()))
	if source == "web" {
		log.Println("Gather source: web only")
		return gather.GatherFromWeb(year, month)
	}

	log.Println("Gather source: api (prefer), fallback web on failure")
	rates, err := gather.GatherFromApi(year, month)
	if err == nil {
		return rates, nil
	}
	log.Println("Gather from api failed, fallback to web:", err)
	if notifyOnApiFail {
		apiURL := expandAPIURL(year, month)
		notify.NotifyApiFallback(year, month, apiURL, err)
	}
	return gather.GatherFromWeb(year, month)
}

func expandAPIURL(year, month string) string {
	tpl := config.GetExchangeRateGatherApi()
	u := strings.ReplaceAll(tpl, "{YEAR}", year)
	return strings.ReplaceAll(u, "{MONTH}", month)
}

// BackfillInverseRates 按月份范围补写缺少的 X→EUR 行（基于库内已有 EUR→X，rate=1/原rate）
func BackfillInverseRates(fromYM, toYM string) error {
	from, err := parseYearMonth(fromYM)
	if err != nil {
		return fmt.Errorf("invalid --from %q: %w", fromYM, err)
	}
	to, err := parseYearMonth(toYM)
	if err != nil {
		return fmt.Errorf("invalid --to %q: %w", toYM, err)
	}
	if to.Before(from) {
		return fmt.Errorf("--to %s is before --from %s", toYM, fromYM)
	}

	var rows []model.ExchangeRate
	if err := config.DB.Select(&rows, model.QueryEurAsSrcRates); err != nil {
		return fmt.Errorf("query EUR rates: %w", err)
	}

	inserted, skipped, existed := 0, 0, 0
	for _, row := range rows {
		ym, ok := parseValidMonthLoose(row.ValidMonth)
		if !ok || ym.Before(from) || ym.After(to) {
			continue
		}
		if row.Rate == 0 {
			log.Println("skip zero rate:", row)
			skipped++
			continue
		}
		inv, ok := gather.InverseOf(row.Rate)
		if !ok {
			skipped++
			continue
		}
		// 反向行沿用库中该正向行的 valid_month 原文，保证与已有唯一键一致
		candidate := model.ExchangeRate{
			CurrencySrc:            row.CurrencyDst,
			CurrencyDst:            "EUR",
			CurrencyDstDescription: gather.DescForeignToEur(row.CurrencyDst),
			Rate:                   inv,
			ValidMonth:             row.ValidMonth,
		}
		var count int
		if err := config.DB.Get(&count, model.QueryExchangeRateExists, candidate.CurrencySrc, candidate.CurrencyDst, candidate.ValidMonth); err != nil {
			log.Println("Query exchange rate error: ", err)
			continue
		}
		if count > 0 {
			existed++
			continue
		}
		if _, err := config.DB.NamedExec(model.InsertExchangeRate, candidate); err != nil {
			log.Println("Save exchange rate error: ", err)
			continue
		}
		log.Println("Backfilled inverse: ", candidate)
		inserted++
	}
	log.Printf("backfill done: inserted=%d already_existed=%d skipped=%d (from=%s to=%s)\n", inserted, existed, skipped, fromYM, toYM)
	return nil
}

func parseYearMonth(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	t, err := time.Parse("2006-01", s)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC), nil
}

// parseValidMonthLoose 兼容库中 2026-7 / 2026-07
func parseValidMonthLoose(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	parts := strings.Split(s, "-")
	if len(parts) != 2 {
		return time.Time{}, false
	}
	y, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || m < 1 || m > 12 {
		return time.Time{}, false
	}
	return time.Date(y, time.Month(m), 1, 0, 0, 0, 0, time.UTC), true
}
