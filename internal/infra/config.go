package infra

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Config struct {
	Timezone string
	Encoding string
	Port     int
	DB       DBConfig
}
type DBConfig struct {
	User string
	Pass string
	Host string
	Port string
	Name string
}

func LoadCfg() *Config {
	tz := os.Getenv("TZ")
	if tz == "" {
		tz = "Asia/Shanghai"
	}
	loc, err := time.LoadLocation(tz) //LoadLocaton（）方法直接会返回可选参数err，供你做错误处理，人性的编程习惯
	if err != nil {
		log.Fatalf("Invalid timezone: %v", err)
	}
	time.Local = loc

	port := 8080
	if p := os.Getenv("PORT"); p != "" {
		fmt.Sscanf(p, "%d", &port)
	}
	// Go 默认就是 UTF-8，无需额外设置
	return &Config{
		Timezone: tz,
		Encoding: "UTF-8",
		Port:     port,
		DB: DBConfig{
			User: os.Getenv("DB_USER"),
			Pass: os.Getenv("DB_PASS"),
			Host: os.Getenv("DB_HOST"),
			Port: os.Getenv("DB_PORT"),
			Name: os.Getenv("DB_NAME"),
		},
	}
}
