package config

import (
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/theartofdevel/logging"
)

type ConfigHolder struct {
	value atomic.Value
}

func (cfg *ConfigHolder) Get() *AppConfig {
	return cfg.value.Load().(*AppConfig)
}

func (cfg *ConfigHolder) Store(conf *AppConfig) {
	cfg.value.Store(conf)
}

type AppConfig struct {
	Name   string      `yaml:"name" env-default:"AdsService"`
	IsProd bool        `yaml:"is_prod" env_default:"false"`
	HTTP   HTTPCfg     `yaml:"http"`
	JWT    JWTConfig   `yaml:"jwt"`
	MySQL  MySQLConfig `yaml:"my_sql"`
	Redis  RedisConfig `yaml:"redis"`
}

type HTTPCfg struct {
	Port         string `yaml:"port" env-default:":8080"`
	ReadTimeout  int    `yaml:"read_timeout" env-default:"15"`
	WriteTimeout int    `yaml:"write_timeout" env-default:"15"`
}

type JWTConfig struct {
	Secret     string        `yaml:"secret"`
	Aud        string        `yaml:"audience"`
	Iss        string        `yaml:"issuer"`
	AccessTTL  time.Duration `yaml:"access_ttl" env-default:"5m"`
	RefreshTTL time.Duration `yaml:"refresh_ttl" env-default:"720h"`
}

type RedisConfig struct {
	Host     string        `yaml:"host"`
	Password string        `yaml:"password"`
	DB       int           `yaml:"db"`
	TTL      time.Duration `yaml:"ttl" env-default:"10m"`
}

type MySQLConfig struct {
	DSN   string `yaml:"dsn"`
	Limit int32  `yaml:"limit"`
}

var CfgHolder *ConfigHolder

func LoadConfig(path string) {
	var Config AppConfig

	err := cleanenv.ReadConfig(path, &Config)
	if err != nil {
		desc, err := cleanenv.GetDescription(Config, nil)
		if err != nil {
			slog.Error("An error occurred", logging.ErrAttr(err))
			panic(err)
		}

		slog.Error("Failed to read the config file",
			logging.ErrAttr(err),
			slog.String("Description", desc))
		panic(err)
	}

	CfgHolder.Store(&Config)
}
