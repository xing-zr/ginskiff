package config

import (
	"log"
	"path/filepath"
	"time"

	viperlib "github.com/spf13/viper"
)

var viper *viperlib.Viper

// Path 路径配置
type Path struct {
	Root    string `mapstructure:"root_path"`
	App     string
	Public  string
	Runtime string
	Log     string
}

// DB 数据库配置
type DB struct {
	DBDriver        string        `mapstructure:"db_driver"`
	Host            string        `mapstructure:"host"`
	Name            string        `mapstructure:"name"`
	Username        string        `mapstructure:"username"`
	Password        string        `mapstructure:"password"`
	Prefix          string        `mapstructure:"prefix"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	ConnectTimeout  time.Duration `mapstructure:"connect_timeout"`
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	SlowThreshold   time.Duration `mapstructure:"slow_threshold"`
}

// Redis Redis配置
type Redis struct {
	Host            string   `mapstructure:"host"`
	Password        string   `mapstructure:"password"`
	DefaultDB       int      `mapstructure:"default_db"`
	SentinelService string   `mapstructure:"sentinel_service"`
	SentinelAddrs   []string `mapstructure:"sentinel_addrs"`
	PoolSize        int      `mapstructure:"pool_size"`
	MinIdleConns    int      `mapstructure:"min_idle_conns"`
	MaxRetries      int      `mapstructure:"max_retries"`
}

type Logger struct {
	Filename  string `mapstructure:"filename"`
	LogType   string `mapstructure:"log_type"`
	LogLevel  string `mapstructure:"log_level"`
	MaxSize   int    `mapstructure:"max_size"`
	MaxBackup int    `mapstructure:"max_backup"`
	MaxAge    int    `mapstructure:"max_age"`
	Compress  bool   `mapstructure:"compress"`
}

// Config 配置聚合
type Config struct {
	AppDebug         bool          `mapstructure:"app_debug"`
	HttpPort         string        `mapstructure:"http_port"`
	HTTPReadTimeout  time.Duration `mapstructure:"http_read_timeout"`
	HTTPWriteTimeout time.Duration `mapstructure:"http_write_timeout"`
	HTTPIdleTimeout  time.Duration `mapstructure:"http_idle_timeout"`
	Path             Path          `mapstructure:"path"`
	DB               DB            `mapstructure:"db"`
	Redis            Redis         `mapstructure:"redis"`
	Logger           Logger        `mapstructure:"logger"`
}

var Conf Config

func Init(configPath string) {
	// create viper instance
	viper = viperlib.New()
	viper.SetConfigName("config.yaml")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configPath)

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
	if err := viper.Unmarshal(&Conf); err != nil {
		log.Fatalf("[fatal] %s\n", err)
	}
	applyDefaults()

	// 定义路径
	Conf.Path.App = Conf.Path.Root + string(filepath.Separator) + "app"
	Conf.Path.Public = Conf.Path.Root + string(filepath.Separator) + "public"
	Conf.Path.Runtime = Conf.Path.Root + string(filepath.Separator) + "runtime"
	Conf.Path.Log = Conf.Path.Runtime + string(filepath.Separator) + "logs"
}

func applyDefaults() {
	if Conf.Logger.LogLevel == "" {
		if Conf.AppDebug {
			Conf.Logger.LogLevel = "debug"
		} else {
			Conf.Logger.LogLevel = "info"
		}
	}
	if Conf.Logger.Filename == "" {
		Conf.Logger.Filename = "logs/logs.log"
	}
	if Conf.Logger.LogType == "" {
		Conf.Logger.LogType = "daily"
	}
	if Conf.Logger.MaxSize == 0 {
		Conf.Logger.MaxSize = 100
	}
	if Conf.Logger.MaxBackup == 0 {
		Conf.Logger.MaxBackup = 30
	}
	if Conf.Logger.MaxAge == 0 {
		Conf.Logger.MaxAge = 7
	}
	if Conf.DB.MaxOpenConns == 0 {
		Conf.DB.MaxOpenConns = 200
	}
	if Conf.DB.MaxIdleConns == 0 {
		Conf.DB.MaxIdleConns = 10
	}
	if Conf.DB.ConnMaxLifetime == 0 {
		Conf.DB.ConnMaxLifetime = time.Hour
	}
	if Conf.DB.ConnectTimeout == 0 {
		Conf.DB.ConnectTimeout = 3 * time.Second
	}
	if Conf.DB.ReadTimeout == 0 {
		Conf.DB.ReadTimeout = 5 * time.Second
	}
	if Conf.DB.WriteTimeout == 0 {
		Conf.DB.WriteTimeout = 5 * time.Second
	}
	if Conf.DB.SlowThreshold == 0 {
		Conf.DB.SlowThreshold = 200 * time.Millisecond
	}
	if Conf.HTTPReadTimeout == 0 {
		Conf.HTTPReadTimeout = 10 * time.Second
	}
	if Conf.HTTPWriteTimeout == 0 {
		Conf.HTTPWriteTimeout = 30 * time.Second
	}
	if Conf.HTTPIdleTimeout == 0 {
		Conf.HTTPIdleTimeout = 60 * time.Second
	}
	if Conf.Redis.PoolSize == 0 {
		Conf.Redis.PoolSize = 20
	}
	if Conf.Redis.MinIdleConns == 0 {
		Conf.Redis.MinIdleConns = 5
	}
	if Conf.Redis.MaxRetries == 0 {
		Conf.Redis.MaxRetries = 3
	}
}
