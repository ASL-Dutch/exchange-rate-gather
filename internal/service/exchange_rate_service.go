package service

import (
	"exchange-rate-gather/internal/config"
	"exchange-rate-gather/internal/model"
	"exchange-rate-gather/internal/service/gather"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// saveRatesToDb 将汇率列表按 currency-dst（非 EUR 一侧）过滤后写入数据库
func saveRatesToDb(rates []model.ExchangeRate) {
	dsts := config.GetCurrencyDst()
	for _, rate := range rates {
		if !shouldSaveRate(rate, dsts) {
			continue
		}
		log.Println("Save exchange rate: ", rate)
		var count int
		err := config.DB.Get(&count, model.QueryExchangeRateExists, rate.CurrencySrc, rate.CurrencyDst, rate.ValidMonth)
		if err != nil {
			log.Println("Query exchange rate error: ", err)
			continue
		}
		if count > 0 {
			log.Println("Exchange rate already exists: ", rate)
		} else {
			_, err = config.DB.NamedExec(model.InsertExchangeRate, rate)
			if err != nil {
				log.Println("Save exchange rate error: ", err)
			}
		}
	}
}

// shouldSaveRate：currency-dst 为空则全量；否则按外币代码过滤，使 EUR↔USD 两条都能写入
func shouldSaveRate(rate model.ExchangeRate, dsts string) bool {
	if dsts == "" {
		return true
	}
	foreign := rate.CurrencyDst
	if rate.CurrencySrc != "EUR" {
		foreign = rate.CurrencySrc
	}
	return strings.Contains(dsts, foreign)
}

// GatherExchangeRatesAndSave 统一入口：根据配置 exchange-rate-gather.source 选择 api 或 web 获取汇率并落库
func GatherExchangeRatesAndSave(year, month string) {
	source := strings.ToLower(strings.TrimSpace(config.GetExchangeRateGatherSource()))
	var rates []model.ExchangeRate
	var err error
	if source == "web" {
		log.Println("Gather source: web")
		rates, err = gather.GatherFromWeb(year, month)
	} else {
		log.Println("Gather source: api")
		rates, err = gather.GatherFromApi(year, month)
	}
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

// GetRates 命令行查询汇率
func GetRates(year, month string) ([]model.ExchangeRate, error) {
	source := strings.ToLower(strings.TrimSpace(config.GetExchangeRateGatherSource()))
	if source == "api" {
		return gather.GatherFromApi(year, month)
	}
	return gather.GatherFromWeb(year, month)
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
			CurrencyDstDescription: "EURO",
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
