package scheduler

import (
	"fmt"
	"log"
	"sort"
	"time"

	"coindata/internal/binance"
	"coindata/internal/redis"

	"github.com/robfig/cron/v3"
)

// Scheduler 定时任务调度器
type Scheduler struct {
	cron          *cron.Cron
	binanceClient *binance.Client
	redisAddr     string
	redisPassword string
	symbols       []string
	intervals     []binance.KlineInterval
}

// NewScheduler 创建新的定时任务调度器
func NewScheduler(binanceClient *binance.Client, redisClient *redis.Client, symbols []string, intervals []binance.KlineInterval) *Scheduler {
	// 从redisClient中提取连接信息
	opt := redisClient.Options()

	return &Scheduler{
		cron:          cron.New(),
		binanceClient: binanceClient,
		redisAddr:     opt.Addr,
		redisPassword: opt.Password,
		symbols:       symbols,
		intervals:     intervals,
	}
}

// Start 启动定时任务
func (s *Scheduler) Start() {
	// 为不同的时间间隔设置不同的定时任务
	for _, interval := range s.intervals {
		var cronExpr string
		switch interval {
		case binance.Interval1m:
			// 每分钟执行一次
			cronExpr = "* * * * *"
		case binance.Interval5m:
			// 每小时的0、5、10、15、20、25、30、35、40、45、50、55分钟执行
			cronExpr = "0,5,10,15,20,25,30,35,40,45,50,55 * * * *"
		case binance.Interval15m:
			// 每小时的15、30、45、00分钟执行
			cronExpr = "0,15,30,45 * * * *"
		case binance.Interval30m:
			// 每小时的00、30分钟执行
			cronExpr = "0,30 * * * *"
		case binance.Interval1h:
			// 每小时的01分钟执行
			cronExpr = "1 * * * *"
		case binance.Interval2h:
			// 每2小时的01分钟执行
			cronExpr = "1 */2 * * *"
		case binance.Interval4h:
			// 每4小时的01分钟执行
			cronExpr = "1 */4 * * *"
		case binance.Interval6h:
			// 每6小时的01分钟执行
			cronExpr = "1 */6 * * *"
		case binance.Interval8h:
			// 每8小时的01分钟执行
			cronExpr = "1 */8 * * *"
		case binance.Interval12h:
			// 每12小时的01分钟执行
			cronExpr = "1 */12 * * *"
		case binance.Interval1d:
			// 每天的北京时间8:00执行（UTC时间0:00）
			cronExpr = "0 0 * * *"
		case binance.Interval3d:
			// 每3天的北京时间8:00执行（UTC时间0:00）
			cronExpr = "0 0 */3 * *"
		case binance.Interval1w:
			// 每周一的北京时间8:00执行（UTC时间0:00）
			cronExpr = "0 0 * * 1"
		case binance.Interval1M:
			// 每月1日的北京时间8:00执行（UTC时间0:00）
			cronExpr = "0 0 1 * *"
		default:
			// 默认不执行
			cronExpr = "0 0 31 2 *" // 2月31日，永远不会执行
		}

		_, err := s.cron.AddFunc(cronExpr, func() {
			s.fetchKlinesByInterval(string(interval))
		})
		if err != nil {
			log.Fatalf("Error adding cron job for interval %s: %v", interval, err)
		}
	}

	// 启动定时任务
	s.cron.Start()
	log.Println("Scheduler started")
}

// Stop 停止定时任务
func (s *Scheduler) Stop() {
	s.cron.Stop()
	log.Println("Scheduler stopped")
}

// fetchKlines 获取K线数据
func (s *Scheduler) fetchKlines() {
	log.Println("Fetching klines data...")

	for _, symbol := range s.symbols {
		for _, interval := range s.intervals {
			s.fetchKlinesForSymbol(symbol, interval)
		}
	}
}

// fetchKlinesByInterval 根据指定的时间间隔获取K线数据
func (s *Scheduler) fetchKlinesByInterval(interval string) {
	log.Printf("Fetching klines data for interval: %s", interval)

	for _, symbol := range s.symbols {
		s.fetchKlinesForSymbol(symbol, binance.KlineInterval(interval))
	}
}

// fetchKlinesForSymbol 获取指定交易对和时间间隔的K线数据
func (s *Scheduler) fetchKlinesForSymbol(symbol string, interval binance.KlineInterval) {
	// 最多重试3次
	maxRetries := 3
	var klines []binance.Kline
	var err error

	// 根据时间间隔创建对应的Redis客户端
	redisClient := redis.NewClientByInterval(s.redisAddr, s.redisPassword, string(interval))
	defer redisClient.Close()

	// 获取Redis中已有的数据
	var existingKlines []map[string]interface{}
	err = redisClient.GetKlines(symbol, string(interval), &existingKlines)

	// 根据时间维度设置不同的数据保留条数
	keepCount := getKeepCountForInterval(interval)

	// 计算需要获取的K线数据条数
	fetchLimit := 1 // 默认只获取最新的一条

	// 分析现有数据，确定需要获取的数据范围
	startTime := int64(0)
	if len(existingKlines) > 0 {
		// 排序现有数据（从旧到新）
		sort.Slice(existingKlines, func(i, j int) bool {
			openTimeI := int64(existingKlines[i]["OpenTime"].(float64))
			openTimeJ := int64(existingKlines[j]["OpenTime"].(float64))
			return openTimeI < openTimeJ
		})

		// 获取最新的K线时间
		latestKline := existingKlines[len(existingKlines)-1]
		latestCloseTime := int64(latestKline["CloseTime"].(float64))

		// 使用最新K线的CloseTime作为新K线的StartTime
		startTime = latestCloseTime + 1

		// 计算当前时间应该对应的K线时间
		now := time.Now()
		expectedOpenTime := getExpectedOpenTime(now, interval)

		// 确保expectedOpenTime不超过当前时间
		nowMillis := now.UnixMilli()
		if expectedOpenTime > nowMillis {
			expectedOpenTime = nowMillis
		}

		// 计算时间差，确定需要获取的数据条数
		if expectedOpenTime > int64(latestKline["OpenTime"].(float64)) {
			// 根据时间间隔计算每条K线的时间跨度
			intervalDuration := getIntervalDuration(interval)

			// 计算需要获取的条数
			timeDiff := expectedOpenTime - int64(latestKline["OpenTime"].(float64))
			fetchLimit = int(timeDiff/intervalDuration.Milliseconds()) + 1

			log.Printf("Detected missing klines for %s %s, need to fetch %d records from %d",
				symbol, interval, fetchLimit, startTime)
		}
	} else {
		// 没有现有数据，获取保留条数的数据
		fetchLimit = keepCount
		log.Printf("No existing klines for %s %s, fetching %d records", symbol, interval, fetchLimit)
	}

	for i := 0; i < maxRetries; i++ {
		// 获取K线数据
		if startTime > 0 {
			// 使用指定的开始时间获取K线数据
			klines, err = s.binanceClient.GetKlinesWithStartTime(symbol, interval, fetchLimit, startTime)
		} else {
			// 获取最新的K线数据
			klines, err = s.binanceClient.GetKlines(symbol, interval, fetchLimit)
		}
		if err == nil && len(klines) > 0 {
			break
		}
		log.Printf("Error fetching klines for %s %s (attempt %d/%d): %v", symbol, interval, i+1, maxRetries, err)
		// 等待1秒后重试
		time.Sleep(1 * time.Second)
	}

	if err != nil {
		log.Printf("Failed to fetch klines for %s %s after %d attempts: %v", symbol, interval, maxRetries, err)
		return
	}

	// 检查是否获取到了数据
	if len(klines) == 0 {
		log.Printf("No klines data received for %s %s", symbol, interval)
		return
	}

	// 合并数据并去重
	mergedKlines := mergeAndDeduplicateKlines(existingKlines, klines)

	// 只保留最新的指定数量的数据
	finalKlines := keepLatestKlines(mergedKlines, keepCount)

	// 存储到Redis
	err = redisClient.SetKlines(symbol, string(interval), finalKlines)
	if err != nil {
		log.Printf("Error storing klines for %s %s: %v", symbol, interval, err)
		return
	}

	// 更新最后更新时间
	err = redisClient.SetLastUpdateTime(symbol, string(interval), time.Now().Unix())
	if err != nil {
		log.Printf("Error updating last update time for %s %s: %v", symbol, interval, err)
		return
	}

	log.Printf("Successfully fetched and stored klines for %s %s, kept %d records", symbol, interval, len(finalKlines))
}

// mergeAndDeduplicateKlines 合并K线数据并去重
func mergeAndDeduplicateKlines(existing []map[string]interface{}, newKlines []binance.Kline) []map[string]interface{} {
	// 使用map来存储数据，key为OpenTime，用于去重
	klinesMap := make(map[int64]map[string]interface{})

	// 添加已有数据
	for _, kline := range existing {
		if openTime, ok := kline["OpenTime"].(float64); ok {
			klinesMap[int64(openTime)] = kline
		}
	}

	// 添加新数据，会覆盖已有数据中的相同时间的数据
	for _, kline := range newKlines {
		// 将binance.Kline转换为map[string]interface{}
		klineMap := map[string]interface{}{
			"OpenTime":                 float64(kline.OpenTime),
			"Open":                     kline.Open,
			"High":                     kline.High,
			"Low":                      kline.Low,
			"Close":                    kline.Close,
			"Volume":                   kline.Volume,
			"CloseTime":                float64(kline.CloseTime),
			"QuoteAssetVolume":         kline.QuoteAssetVolume,
			"NumberOfTrades":           kline.NumberOfTrades,
			"TakerBuyBaseAssetVolume":  kline.TakerBuyBaseAssetVolume,
			"TakerBuyQuoteAssetVolume": kline.TakerBuyQuoteAssetVolume,
		}
		klinesMap[kline.OpenTime] = klineMap
	}

	// 将map转换为slice
	result := make([]map[string]interface{}, 0, len(klinesMap))
	for _, kline := range klinesMap {
		result = append(result, kline)
	}

	// 按时间戳排序（从旧到新）
	sort.Slice(result, func(i, j int) bool {
		openTimeI := int64(result[i]["OpenTime"].(float64))
		openTimeJ := int64(result[j]["OpenTime"].(float64))
		return openTimeI < openTimeJ
	})

	return result
}

// getKeepCountForInterval 根据时间间隔获取需要保留的数据条数
func getKeepCountForInterval(interval binance.KlineInterval) int {
	switch interval {
	case binance.Interval1m:
		return 600 // 1分钟线保留600条
	case binance.Interval5m:
		return 600 // 5分钟线保留200条
	case binance.Interval15m:
		return 300 // 15分钟线保留200条
	case binance.Interval30m:
		return 200 // 30分钟线保留200条
	case binance.Interval1h:
		return 240 // 1小时线保留70条
	case binance.Interval2h:
		return 120 // 2小时线保留70条
	case binance.Interval4h:
		return 60 // 4小时线保留70条
	case binance.Interval6h:
		return 40 // 6小时线保留70条
	case binance.Interval8h:
		return 30 // 8小时线保留70条
	case binance.Interval12h:
		return 20 // 12小时线保留70条
	case binance.Interval1d:
		return 150 // 日线保留200条
	case binance.Interval3d:
		return 50 // 3日线保留200条
	case binance.Interval1w:
		return 120 // 周线保留200条
	case binance.Interval1M:
		return 36 // 月线保留200条
	default:
		return 100 // 默认保留100条
	}
}

// keepLatestKlines 只保留最新的指定数量的K线数据
func keepLatestKlines(klines []map[string]interface{}, count int) []map[string]interface{} {
	if len(klines) <= count {
		return klines
	}

	// 只返回最后count条数据
	return klines[len(klines)-count:]
}

// getExpectedOpenTime 计算当前时间应该对应的K线开盘时间
func getExpectedOpenTime(now time.Time, interval binance.KlineInterval) int64 {
	duration := getIntervalDuration(interval)

	// 计算从Unix时间戳0开始的完整间隔数
	epoch := time.Unix(0, 0)
	elapsed := now.Sub(epoch)
	intervals := elapsed / duration

	// 计算预期的开盘时间
	expectedTime := epoch.Add(intervals * duration)

	return expectedTime.UnixMilli()
}

// getIntervalDuration 获取时间间隔对应的持续时间
func getIntervalDuration(interval binance.KlineInterval) time.Duration {
	switch interval {
	case binance.Interval1m:
		return time.Minute
	case binance.Interval5m:
		return 5 * time.Minute
	case binance.Interval15m:
		return 15 * time.Minute
	case binance.Interval30m:
		return 30 * time.Minute
	case binance.Interval1h:
		return time.Hour
	case binance.Interval2h:
		return 2 * time.Hour
	case binance.Interval4h:
		return 4 * time.Hour
	case binance.Interval6h:
		return 6 * time.Hour
	case binance.Interval8h:
		return 8 * time.Hour
	case binance.Interval12h:
		return 12 * time.Hour
	case binance.Interval1d:
		return 24 * time.Hour
	case binance.Interval3d:
		return 3 * 24 * time.Hour
	case binance.Interval1w:
		return 7 * 24 * time.Hour
	case binance.Interval1M:
		return 30 * 24 * time.Hour // 近似值，实际月长可能不同
	default:
		return time.Minute
	}
}

// RunOnce 立即执行一次数据获取
func (s *Scheduler) RunOnce() {
	fmt.Println("Running once...")
	s.fetchKlines()
}
