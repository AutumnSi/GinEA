package configs

import (
	"fmt"
	"log"
	"os"
	"sync"

	"gopkg.in/yaml.v3"
)

var (
	once         sync.Once
	GlobalConfig = &Config{}
)

// Config 全局配置结构体
type Config struct {
	App AppConfig      `yaml:"app"`
	DB  DatabaseConfig `yaml:"db"`
	Log LogConfig      `yaml:"log"`
}

// AppConfig 应用配置
type AppConfig struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Port    int    `yaml:"port"`
	Debug   bool   `yaml:"debug"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	UserName        string `yaml:"user"`
	Password        string `yaml:"password"`
	Database        string `yaml:"database"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `yaml:"level"`
	Path       string `yaml:"path"`
	MaxSize    int    `yaml:"max_size"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAge     int    `yaml:"max_age"`
}

// InitConfig 初始化配置
func InitConfig() {
	once.Do(func() {
		// 读取配置文件
		data, err := os.ReadFile("config.yaml")
		if err != nil {
			log.Fatalf("读取配置文件失败: %v", err)
		}

		// 解析YAML配置
		GlobalConfig = &Config{}
		err = yaml.Unmarshal(data, GlobalConfig)
		if err != nil {
			log.Fatalf("解析YAML配置失败: %v", err)
		}

		fmt.Println("配置文件加载成功")
	})
}

func init() {
	InitConfig()
}
