package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"coindata/internal/binance"
	"coindata/internal/redis"
	"coindata/internal/scheduler"
	"coindata/pkg/utils"
)

func main() {
	// 加载配置
	configPath := "configs/config.json"
	config, err := utils.LoadConfig(configPath)
	if err != nil {
		log.Printf("Error loading config: %v, using default config", err)
		config = utils.GetDefaultConfig()
		// 保存默认配置到文件
		err = utils.SaveConfig(config, configPath)
		if err != nil {
			log.Printf("Error saving default config: %v", err)
		}
	}

	// 初始化币安API客户端
	binanceClient := binance.NewClient()

	// 初始化Redis客户端
	redisClient := redis.NewClient(config.Redis.Addr, config.Redis.Password, config.Redis.DB)
	defer redisClient.Close()

	// 转换间隔字符串为KlineInterval类型
	var intervals []binance.KlineInterval
	for _, interval := range config.Intervals {
		intervals = append(intervals, binance.KlineInterval(interval))
	}

	// 初始化定时任务调度器
	s := scheduler.NewScheduler(binanceClient, redisClient, config.Symbols, intervals)

	// 立即执行一次数据获取
	s.RunOnce()

	// 启动定时任务
	s.Start()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// 停止定时任务
	s.Stop()

	fmt.Println("Exiting...")
}