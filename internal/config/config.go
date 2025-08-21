package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server ServerConfig
	Image  ImageConfig
	Chart  ChartConfig
}

type ServerConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type ImageConfig struct {
	MaxWidth    int
	MaxHeight   int
	DefaultFont string
}

type ChartConfig struct {
	DefaultWidth  int
	DefaultHeight int
	MaxDataPoints int
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         getEnv("PORT", "8080"),
			ReadTimeout:  getDurationEnv("READ_TIMEOUT", 10*time.Second),
			WriteTimeout: getDurationEnv("WRITE_TIMEOUT", 10*time.Second),
		},
		Image: ImageConfig{
			MaxWidth:    getIntEnv("MAX_IMAGE_WIDTH", 2000),
			MaxHeight:   getIntEnv("MAX_IMAGE_HEIGHT", 2000),
			DefaultFont: getEnv("DEFAULT_FONT", "/System/Library/Fonts/Arial.ttf"),
		},
		Chart: ChartConfig{
			DefaultWidth:  getIntEnv("CHART_WIDTH", 400),
			DefaultHeight: getIntEnv("CHART_HEIGHT", 300),
			MaxDataPoints: getIntEnv("MAX_DATA_POINTS", 1000),
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}