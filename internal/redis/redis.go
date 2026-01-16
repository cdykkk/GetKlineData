package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

// Client Redis客户端
type Client struct {
	client *redis.Client
	ctx    context.Context
}

// NewClient 创建新的Redis客户端
func NewClient(addr, password string, db int) *Client {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	return &Client{
		client: client,
		ctx:    context.Background(),
	}
}

// GetDB 根据时间间隔获取对应的数据库索引
func GetDB(interval string) int {
	switch interval {
	case "1m":
		return 4
	case "5m":
		return 5
	case "15m":
		return 6
	case "30m":
		return 7
	case "1h":
		return 8
	case "2h":
		return 9
	case "4h":
		return 10
	case "6h":
		return 11
	case "8h":
		return 12
	case "12h":
		return 13
	case "1d":
		return 14
	case "3d":
		return 15
	case "1w":
		return 16
	case "1M":
		return 17
	default:
		return 18
	}
}

// NewClientByInterval 根据时间间隔创建新的Redis客户端
func NewClientByInterval(addr, password string, interval string) *Client {
	db := GetDB(interval)
	return NewClient(addr, password, db)
}

// Options 获取Redis客户端的连接信息
func (c *Client) Options() *redis.Options {
	return c.client.Options()
}

// Close 关闭Redis连接
func (c *Client) Close() error {
	return c.client.Close()
}

// SetKlines 存储K线数据到Redis
func (c *Client) SetKlines(symbol, interval string, klines interface{}) error {
	key := fmt.Sprintf("kline:%s:%s", symbol, interval)

	data, err := json.Marshal(klines)
	if err != nil {
		return err
	}

	// 设置过期时间为永久
	err = c.client.Set(c.ctx, key, data, 0).Err()
	if err != nil {
		return err
	}

	return nil
}

// GetKlines 从Redis获取K线数据
func (c *Client) GetKlines(symbol, interval string, dest interface{}) error {
	key := fmt.Sprintf("kline:%s:%s", symbol, interval)

	data, err := c.client.Get(c.ctx, key).Bytes()
	if err != nil {
		return err
	}

	err = json.Unmarshal(data, dest)
	if err != nil {
		return err
	}

	return nil
}

// SetLastUpdateTime 存储最后更新时间
func (c *Client) SetLastUpdateTime(symbol, interval string, timestamp int64) error {
	key := fmt.Sprintf("kline:%s:%s:update_time", symbol, interval)

	err := c.client.Set(c.ctx, key, timestamp, 24*time.Hour).Err()
	if err != nil {
		return err
	}

	return nil
}

// GetLastUpdateTime 获取最后更新时间
func (c *Client) GetLastUpdateTime(symbol, interval string) (int64, error) {
	key := fmt.Sprintf("kline:%s:%s:update_time", symbol, interval)

	timestamp, err := c.client.Get(c.ctx, key).Int64()
	if err != nil {
		if err == redis.Nil {
			return 0, nil
		}
		return 0, err
	}

	return timestamp, nil
}
