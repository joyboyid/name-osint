package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Sources SourcesConfig `mapstructure:"sources"`
	Search  SearchConfig  `mapstructure:"search"`
}

type SourcesConfig struct {
	Google GoogleConfig `mapstructure:"google"`
}

type GoogleConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	APIKey     string `mapstructure:"api_key"`
	CX         string `mapstructure:"cx"`
	MaxResults int    `mapstructure:"max_results"`
}

type SearchConfig struct {
	Timeout        time.Duration `mapstructure:"timeout"`
	MinScore       float64       `mapstructure:"min_score"`
	DefaultCountry string        `mapstructure:"default_country"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("$HOME/.osint")

	viper.SetDefault("sources.google.enabled", true)
	viper.SetDefault("sources.google.max_results", 10)
	viper.SetDefault("search.timeout", "30s")
	viper.SetDefault("search.min_score", 0.3)
	viper.SetDefault("search.default_country", "Indonesia")

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.BindEnv("sources.google.api_key", "GOOGLE_API_KEY")
	viper.BindEnv("sources.google.cx", "GOOGLE_CX")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	loadDotEnv()

	if key := os.Getenv("GOOGLE_API_KEY"); key != "" {
		viper.Set("sources.google.api_key", key)
	}
	if cx := os.Getenv("GOOGLE_CX"); cx != "" {
		viper.Set("sources.google.cx", cx)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	if cfg.Search.Timeout == 0 {
		cfg.Search.Timeout = 30 * time.Second
	}
	if cfg.Search.MinScore == 0 {
		cfg.Search.MinScore = 0.3
	}
	if cfg.Search.DefaultCountry == "" {
		cfg.Search.DefaultCountry = "Indonesia"
	}
	if cfg.Sources.Google.MaxResults == 0 {
		cfg.Sources.Google.MaxResults = 10
	}

	return &cfg, nil
}

func loadDotEnv() {
	data, err := os.ReadFile(".env")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
}

func (c *Config) Validate() []string {
	var issues []string

	if c.Sources.Google.Enabled {
		if c.Sources.Google.APIKey == "" {
			issues = append(issues, "google: GOOGLE_API_KEY belum diset")
		}
		if c.Sources.Google.CX == "" {
			issues = append(issues, "google: GOOGLE_CX belum diset")
		}
	}

	return issues
}