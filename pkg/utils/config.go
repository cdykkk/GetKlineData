package utils

import (
	"encoding/json"
	"io/ioutil"
)

// Config 配置结构体
type Config struct {
	Redis struct {
		Addr     string `json:"addr"`
		Password string `json:"password"`
		DB       int    `json:"db"`
	} `json:"redis"`
	Symbols   []string `json:"symbols"`
	Intervals []string `json:"intervals"`
}

// LoadConfig 从文件加载配置
func LoadConfig(filePath string) (*Config, error) {
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	var config Config
	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

// GetDefaultConfig 获取默认配置
func GetDefaultConfig() *Config {
	return &Config{
		Redis: struct {
			Addr     string `json:"addr"`
			Password string `json:"password"`
			DB       int    `json:"db"`
		}{
			Addr:     "localhost:6379",
			Password: "",
			DB:       0,
		},
		Symbols:   []string{"BTCUSDT", "ETHUSDT", "BNBUSDT"},
		Intervals: []string{"1m", "1h", "1d"},
	}
}

// SaveConfig 保存配置到文件
func SaveConfig(config *Config, filePath string) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	err = ioutil.WriteFile(filePath, data, 0644)
	if err != nil {
		return err
	}

	return nil
}
