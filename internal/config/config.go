package config

import (
	"time"

	cleanenvport "github.com/wb-go/wbf/config/cleanenv-port"
)

type Config struct {
	App    AppConfig    `yaml:"app" validate:"required"`
	HTTP   HTTPConfig   `yaml:"http" validate:"required"`
	Logger LoggerConfig `yaml:"logger" validate:"required"`
	DB     DBConfig     `yaml:"db" validate:"required"`
	JWT    JWTConfig    `yaml:"jwt" validate:"required"`
}

type AppConfig struct {
	Name string `yaml:"name" env-default:"warehouse-control" validate:"required"`
	Env  string `yaml:"env" env-default:"local" validate:"required"`
}

type HTTPConfig struct {
	Address string        `yaml:"address" env-default:":8080" validate:"required"`
	Timeout time.Duration `yaml:"timeout" env-default:"10s"`
}

type LoggerConfig struct {
	Env        string `yaml:"env" env-default:"local" validate:"required"`
	Filename   string `yaml:"filename"`
	MaxSize    int    `yaml:"max_size"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAge     int    `yaml:"max_age"`
}

type DBConfig struct {
	DSN             string        `env:"POSTGRES_DSN" env-required:"true"`
	MaxOpenConns    int           `yaml:"max_open_conns" env-default:"25"`
	MaxIdleConns    int           `yaml:"max_idle_conns" env-default:"25"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" env-default:"5m"`
}

type JWTConfig struct {
	Secret string        `env:"JWT_SECRET" env-required:"true"`
	TTL    time.Duration `yaml:"ttl" env-default:"24h"`
}

func MustLoad() *Config {
	var cfg Config
	if err := cleanenvport.Load(&cfg); err != nil {
		panic("failed to read config: " + err.Error())
	}

	return &cfg
}
