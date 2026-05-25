package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	FiberPort          int    `mapstructure:"FIBER_PORT"`
	Env                string `mapstructure:"ENV"`
	RateLimitEnabled   bool   `mapstructure:"RATE_LIMIT_ENABLED"`
	RateLimitRequests  int    `mapstructure:"RATE_LIMIT_REQUESTS"`
	RateLimitWindowSec int    `mapstructure:"RATE_LIMIT_WINDOW_SEC"`
}

func LoadConfig() (Config, error) {
	viper.SetDefault("FIBER_PORT", 8001)
	viper.SetDefault("ENV", "development")
	viper.SetDefault("RATE_LIMIT_ENABLED", true)
	viper.SetDefault("RATE_LIMIT_REQUESTS", 100)
	viper.SetDefault("RATE_LIMIT_WINDOW_SEC", 60)
	viper.AutomaticEnv()

	viper.BindEnv("FIBER_PORT")
	viper.BindEnv("ENV")
	viper.BindEnv("RATE_LIMIT_ENABLED")
	viper.BindEnv("RATE_LIMIT_REQUESTS")
	viper.BindEnv("RATE_LIMIT_WINDOW_SEC")

	cfg := Config{}
	err := viper.Unmarshal(&cfg)
	if err != nil {
		return cfg, err
	}

	return cfg, err
}
