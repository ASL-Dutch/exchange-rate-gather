package service

import (
	"fmt"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/config"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/model"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/notify"
	"github.com/JokerLiAnother/exchange-rate-gather/internal/service/gather"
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

// BackfillModeInverse 仅按库内已有 EUR→X 补写缺少的 X→EUR（不请求源站）
const BackfillModeInverse = "inverse"

// BackfillModeAll 按月从源站拉取全量：缺失插入；已存在保留 rate，只修 description
const BackfillModeAll = "all"

// Backfill 按 mode 执行回补/修复。
func Backfill(fromYM, toYM, mode string) error {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = BackfillModeInverse
	}
	switch mode {
	case BackfillModeInverse:
		return BackfillInverseRates(fromYM, toYM)
	case BackfillModeAll:
		return BackfillAllFromSource(fromYM, toYM)
	default:
		return fmt.Errorf("unknown --mode %q (want %s|%s)", mode, BackfillModeInverse, BackfillModeAll)
	}
}

// BackfillInverseRates 按月份范围补写缺少的 X→EUR 行（基于库内已有 EUR→X，rate=1/原rate）
func BackfillInverseRates(fromYM, toYM string) error {
	from, to, err := parseMonthRange(fromYM, toYM)
	if err != nil {
		return err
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
		candidate := model.ExchangeRate{
			CurrencySrc:            row.CurrencyDst,
			CurrencyDst:            "EUR",
			CurrencyDstDescription: gather.DescForeignToEur(row.CurrencyDst),
			Rate:                   inv,
			ValidMonth:             row.ValidMonth,
		}
		n, err := insertIfAbsent(candidate)
		if err != nil {
			log.Println(err)
			continue
		}
		if n == 0 {
			existed++
		} else {
			log.Println("Backfilled inverse: ", candidate)
			inserted++
		}
	}
	log.Printf("backfill inverse done: inserted=%d already_existed=%d skipped=%d (from=%s to=%s)\n",
		inserted, existed, skipped, fromYM, toYM)
	return nil
}

// BackfillAllFromSource 对范围内每月请求源站全量汇率并修复落库：
// - 库中没有的货币对：插入（含双向）
// - 已存在：保留 rate，仅修正 description
func BackfillAllFromSource(fromYM, toYM string) error {
	from, to, err := parseMonthRange(fromYM, toYM)
	if err != nil {
		return err
	}

	labels, err := loadValidMonthLabels()
	if err != nil {
		return err
	}

	var inserted, keptFixed, skipped int
	for ym := from; !ym.After(to); ym = ym.AddDate(0, 1, 0) {
		year := ym.Format("2006")
		month := ym.Format("01")
		log.Printf("backfill all: gather %s-%s from source\n", year, month)
		rates, err := gatherRates(year, month, true)
		if err != nil {
			return fmt.Errorf("gather %s-%s: %w", year, month, err)
		}
		label := resolveValidMonthLabel(ym, labels, year, month)
		for _, rate := range rates {
			rate.ValidMonth = label
			if !rateFitsDecimal10_6(rate.Rate) {
				log.Printf("skip %s→%s rate=%v: exceeds DECIMAL(10,6)\n", rate.CurrencySrc, rate.CurrencyDst, rate.Rate)
				skipped++
				continue
			}
			action, err := upsertKeepRateFixDescription(rate)
			if err != nil {
				log.Println(err)
				skipped++
				continue
			}
			switch action {
			case "inserted":
				inserted++
				log.Println("Inserted: ", rate)
			case "fixed":
				keptFixed++
				log.Println("Kept rate, fixed description: ", rate.CurrencySrc, rate.CurrencyDst, rate.ValidMonth)
			}
		}
		// 新插入的月份标签纳入缓存，后续月一致
		labels[ym] = label
	}
	log.Printf("backfill all done: inserted=%d kept_rate_fixed_desc=%d skipped=%d (from=%s to=%s)\n",
		inserted, keptFixed, skipped, fromYM, toYM)
	return nil
}

func parseMonthRange(fromYM, toYM string) (from, to time.Time, err error) {
	from, err = parseYearMonth(fromYM)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid --from %q: %w", fromYM, err)
	}
	to, err = parseYearMonth(toYM)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid --to %q: %w", toYM, err)
	}
	if to.Before(from) {
		return time.Time{}, time.Time{}, fmt.Errorf("--to %s is before --from %s", toYM, fromYM)
	}
	return from, to, nil
}

func loadValidMonthLabels() (map[time.Time]string, error) {
	var raw []string
	if err := config.DB.Select(&raw, model.QueryDistinctValidMonths); err != nil {
		return nil, fmt.Errorf("query valid_month: %w", err)
	}
	out := make(map[time.Time]string, len(raw))
	for _, s := range raw {
		ym, ok := parseValidMonthLoose(s)
		if !ok {
			continue
		}
		if _, exists := out[ym]; !exists {
			out[ym] = s
		}
	}
	return out, nil
}

func resolveValidMonthLabel(ym time.Time, labels map[time.Time]string, year, month string) string {
	if s, ok := labels[ym]; ok {
		return s
	}
	return gather.FormatValidMonth(year, month)
}

// upsertKeepRateFixDescription：不存在则插入；存在则只更新 description，保留 rate。
func upsertKeepRateFixDescription(rate model.ExchangeRate) (action string, err error) {
	var count int
	if err := config.DB.Get(&count, model.QueryExchangeRateExists, rate.CurrencySrc, rate.CurrencyDst, rate.ValidMonth); err != nil {
		return "", fmt.Errorf("query exists: %w", err)
	}
	if count == 0 {
		if _, err := config.DB.NamedExec(model.InsertExchangeRate, rate); err != nil {
			return "", fmt.Errorf("insert: %w", err)
		}
		return "inserted", nil
	}
	if _, err := config.DB.NamedExec(model.UpdateExchangeRateDescription, rate); err != nil {
		return "", fmt.Errorf("update description: %w", err)
	}
	return "fixed", nil
}

func insertIfAbsent(rate model.ExchangeRate) (inserted int, err error) {
	if !rateFitsDecimal10_6(rate.Rate) {
		return 0, fmt.Errorf("rate exceeds DECIMAL(10,6): %s→%s %v", rate.CurrencySrc, rate.CurrencyDst, rate.Rate)
	}
	var count int
	if err := config.DB.Get(&count, model.QueryExchangeRateExists, rate.CurrencySrc, rate.CurrencyDst, rate.ValidMonth); err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, nil
	}
	if _, err := config.DB.NamedExec(model.InsertExchangeRate, rate); err != nil {
		return 0, err
	}
	return 1, nil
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
