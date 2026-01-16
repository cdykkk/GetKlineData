package binance

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

const (
	BaseURL    = "https://api.binance.com"
	KlinesPath = "/api/v3/klines"
)

// KlineInterval 定义K线间隔
type KlineInterval string

const (
	Interval1m  KlineInterval = "1m"
	Interval5m  KlineInterval = "5m"
	Interval15m KlineInterval = "15m"
	Interval30m KlineInterval = "30m"
	Interval1h  KlineInterval = "1h"
	Interval2h  KlineInterval = "2h"
	Interval4h  KlineInterval = "4h"
	Interval6h  KlineInterval = "6h"
	Interval8h  KlineInterval = "8h"
	Interval12h KlineInterval = "12h"
	Interval1d  KlineInterval = "1d"
	Interval3d  KlineInterval = "3d"
	Interval1w  KlineInterval = "1w"
	Interval1M  KlineInterval = "1M"
)

// Kline 表示币安返回的K线数据
type Kline struct {
	OpenTime                 int64   `json:"openTime"`
	Open                     float64 `json:"open"`
	High                     float64 `json:"high"`
	Low                      float64 `json:"low"`
	Close                    float64 `json:"close"`
	Volume                   float64 `json:"volume"`
	CloseTime                int64   `json:"closeTime"`
	QuoteAssetVolume         float64 `json:"quoteAssetVolume"`
	NumberOfTrades           int     `json:"numberOfTrades"`
	TakerBuyBaseAssetVolume  float64 `json:"takerBuyBaseAssetVolume"`
	TakerBuyQuoteAssetVolume float64 `json:"takerBuyQuoteAssetVolume"`
}

// parseNumber 解析不同类型的数值为int64
func parseNumber(value interface{}) int64 {
	switch v := value.(type) {
	case float64:
		return int64(v)
	case string:
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return int64(f)
		}
	}
	return 0
}

// parseFloat 解析不同类型的数值为float64
func parseFloat(value interface{}) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return 0
}

// Client 币安API客户端
type Client struct {
	client *http.Client
}

// NewClient 创建新的币安API客户端
func NewClient() *Client {
	var transport *http.Transport

	// 检查是否为开发环境
	if os.Getenv("GO_ENV") != "production" {
		// 在开发环境中使用代理
		proxyURL, err := url.Parse("http://127.0.0.1:7890")
		if err != nil {
			log.Printf("Error parsing proxy URL: %v, using direct connection", err)
		} else {
			log.Println("Using proxy for Binance API requests")
			transport = &http.Transport{
				Proxy: http.ProxyURL(proxyURL),
			}
		}
	}

	// 如果没有设置transport，使用默认的
	if transport == nil {
		transport = &http.Transport{}
	}

	return &Client{
		client: &http.Client{
			Timeout:   30 * time.Second,
			Transport: transport,
		},
	}
}

// GetKlines 获取K线数据
func (c *Client) GetKlines(symbol string, interval KlineInterval, limit int) ([]Kline, error) {
	url := fmt.Sprintf("%s%s?symbol=%s&interval=%s&limit=%d", BaseURL, KlinesPath, symbol, interval, limit)
	log.Printf("Fetching klines from URL: %s", url)

	resp, err := c.client.Get(url)
	if err != nil {
		log.Printf("Error making request: %v", err)
		return nil, err
	}
	println(resp)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("API request failed with status code: %d", resp.StatusCode)
		return nil, fmt.Errorf("API request failed with status code: %d", resp.StatusCode)
	}

	log.Printf("API request successful with status code: %d", resp.StatusCode)

	// 币安返回的K线数据是数组格式
	var rawKlines [][]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&rawKlines); err != nil {
		log.Printf("Error decoding response: %v", err)
		return nil, err
	}

	log.Printf("Successfully decoded %d klines", len(rawKlines))

	// 转换为我们的Kline结构体
	klines := make([]Kline, len(rawKlines))
	for i, raw := range rawKlines {
		// 解析时间戳
		openTime := parseNumber(raw[0])
		closeTime := parseNumber(raw[6])

		// 解析价格和成交量等数值
		open := parseFloat(raw[1])
		high := parseFloat(raw[2])
		low := parseFloat(raw[3])
		close := parseFloat(raw[4])
		volume := parseFloat(raw[5])
		quoteAssetVolume := parseFloat(raw[7])
		numberOfTrades := int(parseNumber(raw[8]))
		takerBuyBaseAssetVolume := parseFloat(raw[9])
		takerBuyQuoteAssetVolume := parseFloat(raw[10])

		klines[i] = Kline{
			OpenTime:                 openTime,
			Open:                     open,
			High:                     high,
			Low:                      low,
			Close:                    close,
			Volume:                   volume,
			CloseTime:                closeTime,
			QuoteAssetVolume:         quoteAssetVolume,
			NumberOfTrades:           numberOfTrades,
			TakerBuyBaseAssetVolume:  takerBuyBaseAssetVolume,
			TakerBuyQuoteAssetVolume: takerBuyQuoteAssetVolume,
		}
	}

	log.Printf("Successfully converted klines data")

	return klines, nil
}

// GetKlinesWithStartTime 获取指定开始时间的K线数据
func (c *Client) GetKlinesWithStartTime(symbol string, interval KlineInterval, limit int, startTime int64) ([]Kline, error) {
	url := fmt.Sprintf("%s%s?symbol=%s&interval=%s&limit=%d&startTime=%d", BaseURL, KlinesPath, symbol, interval, limit, startTime)
	log.Printf("Fetching klines from URL: %s", url)

	resp, err := c.client.Get(url)
	if err != nil {
		log.Printf("Error making request: %v", err)
		return nil, err
	}
	//println(resp)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("API request failed with status code: %d", resp.StatusCode)
		return nil, fmt.Errorf("API request failed with status code: %d", resp.StatusCode)
	}

	log.Printf("API request successful with status code: %d", resp.StatusCode)

	// 币安返回的K线数据是数组格式
	var rawKlines [][]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&rawKlines); err != nil {
		log.Printf("Error decoding response: %v", err)
		return nil, err
	}

	log.Printf("Successfully decoded %d klines", len(rawKlines))

	// 转换为我们的Kline结构体
	klines := make([]Kline, len(rawKlines))
	for i, raw := range rawKlines {
		// 解析时间戳
		openTime := parseNumber(raw[0])
		closeTime := parseNumber(raw[6])

		// 解析价格和成交量等数值
		open := parseFloat(raw[1])
		high := parseFloat(raw[2])
		low := parseFloat(raw[3])
		close := parseFloat(raw[4])
		volume := parseFloat(raw[5])
		quoteAssetVolume := parseFloat(raw[7])
		numberOfTrades := int(parseNumber(raw[8]))
		takerBuyBaseAssetVolume := parseFloat(raw[9])
		takerBuyQuoteAssetVolume := parseFloat(raw[10])

		klines[i] = Kline{
			OpenTime:                 openTime,
			Open:                     open,
			High:                     high,
			Low:                      low,
			Close:                    close,
			Volume:                   volume,
			CloseTime:                closeTime,
			QuoteAssetVolume:         quoteAssetVolume,
			NumberOfTrades:           numberOfTrades,
			TakerBuyBaseAssetVolume:  takerBuyBaseAssetVolume,
			TakerBuyQuoteAssetVolume: takerBuyQuoteAssetVolume,
		}
	}

	log.Printf("Successfully converted klines data")

	return klines, nil
}
