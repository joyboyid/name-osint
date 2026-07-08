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
	Google     GoogleConfig     `mapstructure:"google"`
	Serper     SerperConfig     `mapstructure:"serper"`
	RSS        RSSConfig        `mapstructure:"rss"`
	DuckDuckGo DuckDuckGoConfig `mapstructure:"duckduckgo"`
	LHKPN      LHKPNConfig      `mapstructure:"lhkpn"`
	KPK        KPKConfig        `mapstructure:"kpk"`
	PutusanMA  PutusanMAConfig  `mapstructure:"putusan_ma"`
	SearXNG    SearXNGConfig    `mapstructure:"searxng"`
	Maigret    MaigretConfig    `mapstructure:"maigret"`
}

type GoogleConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	APIKey     string `mapstructure:"api_key"`
	CX         string `mapstructure:"cx"`
	MaxResults int    `mapstructure:"max_results"`
}

type SerperConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	APIKey     string `mapstructure:"api_key"`
	MaxResults int    `mapstructure:"max_results"`
}

type RSSFeed struct {
	Name string `mapstructure:"name"`
	URL  string `mapstructure:"url"`
}

type RSSConfig struct {
	Enabled    bool      `mapstructure:"enabled"`
	Feeds      []RSSFeed `mapstructure:"feeds"`
	MaxResults int       `mapstructure:"max_results"`
}

type DuckDuckGoConfig struct {
	Enabled    bool `mapstructure:"enabled"`
	MaxResults int  `mapstructure:"max_results"`
}

type LHKPNConfig struct {
	Enabled          bool   `mapstructure:"enabled"`
	MaxResults       int    `mapstructure:"max_results"`
	RecaptchaToken   string `mapstructure:"recaptcha_token"`
	SerperFallback   bool   `mapstructure:"serper_fallback"`
}

type KPKConfig struct {
	Enabled    bool `mapstructure:"enabled"`
	MaxResults int  `mapstructure:"max_results"`
	LHKPN      bool `mapstructure:"lhkpn"`
	Berita     bool `mapstructure:"berita"`
	Putusan    bool `mapstructure:"putusan"`
	Statistik  bool `mapstructure:"statistik"`
}

type PutusanMAConfig struct {
	Enabled    bool `mapstructure:"enabled"`
	MaxResults int  `mapstructure:"max_results"`
}

type SearXNGConfig struct {
	Enabled    bool     `mapstructure:"enabled"`
	Instance   string   `mapstructure:"instance"`
	Instances  []string `mapstructure:"instances"`
	MaxResults int      `mapstructure:"max_results"`
}

type MaigretConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	Path       string `mapstructure:"path"`
	TopSites   int    `mapstructure:"top_sites"`
	Timeout    int    `mapstructure:"timeout"`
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

	viper.SetDefault("sources.google.enabled", false)
	viper.SetDefault("sources.google.max_results", 10)
	viper.SetDefault("sources.serper.enabled", true)
	viper.SetDefault("sources.serper.max_results", 10)
	viper.SetDefault("sources.rss.enabled", true)
	viper.SetDefault("sources.rss.max_results", 10)
	viper.SetDefault("sources.duckduckgo.enabled", true)
	viper.SetDefault("sources.duckduckgo.max_results", 10)
	viper.SetDefault("sources.lhkpn.enabled", true)
	viper.SetDefault("sources.lhkpn.max_results", 10)
	viper.SetDefault("sources.lhkpn.serper_fallback", true)
	viper.SetDefault("sources.kpk.enabled", true)
	viper.SetDefault("sources.kpk.max_results", 10)
	viper.SetDefault("sources.kpk.lhkpn", true)
	viper.SetDefault("sources.kpk.berita", true)
	viper.SetDefault("sources.kpk.putusan", true)
	viper.SetDefault("sources.kpk.statistik", false)
	viper.SetDefault("sources.putusan_ma.enabled", true)
	viper.SetDefault("sources.putusan_ma.max_results", 10)
	viper.SetDefault("sources.searxng.enabled", true)
	viper.SetDefault("sources.searxng.max_results", 10)
	viper.SetDefault("sources.maigret.enabled", true)
	viper.SetDefault("sources.maigret.top_sites", 100)
	viper.SetDefault("sources.maigret.timeout", 10)
	viper.SetDefault("sources.maigret.max_results", 50)
	viper.SetDefault("search.timeout", "60s")
	viper.SetDefault("search.min_score", 0.3)
	viper.SetDefault("search.default_country", "Indonesia")

	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.BindEnv("sources.google.api_key", "GOOGLE_API_KEY")
	viper.BindEnv("sources.google.cx", "GOOGLE_CX")
	viper.BindEnv("sources.serper.api_key", "SERPER_API_KEY")
	viper.BindEnv("sources.lhkpn.recaptcha_token", "LHKPN_RECAPTCHA_TOKEN")
	viper.BindEnv("sources.searxng.instance", "SEARXNG_INSTANCE")
	viper.BindEnv("sources.maigret.path", "MAIGRET_PATH")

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
	if key := os.Getenv("SERPER_API_KEY"); key != "" {
		viper.Set("sources.serper.api_key", key)
	}
	if token := os.Getenv("LHKPN_RECAPTCHA_TOKEN"); token != "" {
		viper.Set("sources.lhkpn.recaptcha_token", token)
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
	if cfg.Sources.Serper.MaxResults == 0 {
		cfg.Sources.Serper.MaxResults = 10
	}
	if cfg.Sources.RSS.MaxResults == 0 {
		cfg.Sources.RSS.MaxResults = 10
	}
	if cfg.Sources.DuckDuckGo.MaxResults == 0 {
		cfg.Sources.DuckDuckGo.MaxResults = 10
	}
	if cfg.Sources.LHKPN.MaxResults == 0 {
		cfg.Sources.LHKPN.MaxResults = 10
	}
	if cfg.Sources.KPK.MaxResults == 0 {
		cfg.Sources.KPK.MaxResults = 10
	}
	if cfg.Sources.PutusanMA.MaxResults == 0 {
		cfg.Sources.PutusanMA.MaxResults = 10
	}
	if cfg.Sources.SearXNG.MaxResults == 0 {
		cfg.Sources.SearXNG.MaxResults = 10
	}
	if cfg.Sources.Maigret.TopSites == 0 {
		cfg.Sources.Maigret.TopSites = 100
	}
	if cfg.Sources.Maigret.Timeout == 0 {
		cfg.Sources.Maigret.Timeout = 10
	}
	if cfg.Sources.Maigret.MaxResults == 0 {
		cfg.Sources.Maigret.MaxResults = 50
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

	if c.Sources.Serper.Enabled && c.Sources.Serper.APIKey == "" {
		issues = append(issues, "serper: SERPER_API_KEY belum diset (sumber ini dilewati)")
	}
	if c.Sources.Google.Enabled && (c.Sources.Google.APIKey == "" || c.Sources.Google.CX == "") {
		issues = append(issues, "google: API key/CX belum lengkap (sumber ini dilewati)")
	}

	if !c.HasAvailableSource() {
		issues = append(issues, "tidak ada sumber pencarian yang aktif — aktifkan minimal satu sumber")
	}

	return issues
}

func (c *Config) HasAvailableSource() bool {
	if c.Sources.Serper.Enabled && c.Sources.Serper.APIKey != "" {
		return true
	}
	if c.Sources.Google.Enabled && c.Sources.Google.APIKey != "" && c.Sources.Google.CX != "" {
		return true
	}
	if c.Sources.RSS.Enabled {
		return true
	}
	if c.Sources.DuckDuckGo.Enabled {
		return true
	}
	if c.Sources.LHKPN.Enabled {
		return true
	}
	if c.Sources.KPK.Enabled {
		return true
	}
	if c.Sources.PutusanMA.Enabled {
		return true
	}
	if c.Sources.SearXNG.Enabled {
		return true
	}
	if c.Sources.Maigret.Enabled {
		return true
	}
	return false
}