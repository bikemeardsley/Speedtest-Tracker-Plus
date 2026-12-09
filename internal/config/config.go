// Package config
package config

import (
	"fmt"
	"os"
	"slices"

	"github.com/adhocore/gronx"
	"github.com/henrywhitaker3/windowframe/v2/config"
	"github.com/henrywhitaker3/windowframe/v2/duration"
	"github.com/henrywhitaker3/windowframe/v2/log"
	"github.com/joho/godotenv"
)

type App struct {
	URL string `env:"URL,default=http://localhost:8080"`
	// Only used for local dev where the ui and api are on different ports
	UIURL string `env:"UI_URL"`
	UIDir string `env:"UI_DIR,default=ui"`
}

type Database struct {
	Driver string                `env:"DRIVER, default=sqlite"`
	URL    config.RedactedString `env:"URL, default=db.sqlite"`
}

type Runtime struct {
	Hostname                 string                  `env:"HOSTNAME"`
	PSK                      config.RedactedString   `env:"PSK"`
	ManagementTokens         []config.RedactedString `env:"MANAGEMENT_TOKENS"`
	ManagementAllowedOrigins []string                `env:"MANAGEMENT_ALLOWED_ORIGINS,default=http://localhost:7402"`
}

type Auth struct {
	Enabled bool `env:"ENABLED"`

	IssuerURL    string                `env:"ISSUER_URL"`
	ClientID     string                `env:"CLIENT_ID"`
	ClientSecret config.RedactedString `env:"CLIENT_SECRET"`
	Scopes       string                `env:"SCOPES, default=openid profile email groups offline_access"`
	GroupsClaim  string                `env:"GROUPS_CLAIM, default=groups"`
	AdminGroup   string                `env:"ADMIN_GROUP, default=admin"`
}

func (a Auth) vaildate() error {
	if !a.Enabled {
		return nil
	}

	if a.IssuerURL != "" && a.ClientID != "" && a.ClientSecret != "" && a.Scopes != "" &&
		a.GroupsClaim != "" &&
		a.AdminGroup != "" {
		return nil
	}

	return fmt.Errorf("incomplete auth config")
}

type HistoricalWeather struct {
	Enabled  bool                  `env:"ENABLED"`
	Provider string                `env:"PROVIDER"`
	APIKey   config.RedactedString `env:"API_KEY"`
}

type Weather struct {
	Enabled    bool                  `env:"ENABLED"`
	Provider   string                `env:"PROVIDER"`
	APIKey     config.RedactedString `env:"API_KEY"`
	Longitude  float64               `env:"LON"`
	Latitude   float64               `env:"LAT"`
	Historical HistoricalWeather     `env:",prefix=HISTORICAL_"`
}

func (w Weather) validate() error {
	if !w.Enabled {
		return nil
	}

	if !slices.Contains([]string{"openweathermap"}, w.Provider) {
		return fmt.Errorf("invalid provider %s", w.Provider)
	}

	return nil
}

type Config struct {
	App App `env:",prefix=APP_"`

	Auth Auth `env:",prefix=AUTH_"`

	LogLevel   string `env:"LOG_LEVEL"`
	AcceptUELA bool   `env:"ACCEPT_EULA"`

	Database Database `env:",prefix=DB_"`
	Runtime  Runtime  `env:",prefix=RUNTIME_"`

	Schedule string `env:"TEST_SCHEDULE, default=5 */2 * * *"`
	Server   []int  `env:"TEST_SERVER"`
	// If 0, then retention is turned off
	RetentionDays duration.StringDuration `env:"RETENTION_DAYS"`

	Notifications Notifications

	Weather Weather `env:",prefix=WEATHER_"`

	Cloudflare Provider `env:",prefix=CLOUDFLARE_"`
	LibreSpeed Provider `env:",prefix=LIBRESPEED_"`
	Iperf3     Provider `env:",prefix=IPERF3_"`
}

// Provider configures a speedtest provider besides Ookla. Without a schedule it only runs on demand.
type Provider struct {
	Enabled  bool   `env:"ENABLED"`
	Schedule string `env:"SCHEDULE"`
	// Server is the provider's own server ID to test against; empty picks one automatically
	Server []int `env:"SERVER"`
	// Host is the iperf3 servers to test against, host or host:port; iperf3 has no public list
	Host []string `env:"HOST"`
}

const (
	Ookla      = "ookla"
	Cloudflare = "cloudflare"
	LibreSpeed = "librespeed"
	Iperf3     = "iperf3"
)

// Providers returns the enabled providers with their schedules; an empty schedule means on demand only
func (c Config) Providers() map[string]Provider {
	out := map[string]Provider{
		Ookla: {Enabled: true, Schedule: c.Schedule, Server: c.Server},
	}
	if c.Cloudflare.Enabled {
		out[Cloudflare] = c.Cloudflare
	}
	if c.LibreSpeed.Enabled {
		out[LibreSpeed] = c.LibreSpeed
	}
	if c.Iperf3.Enabled {
		out[Iperf3] = c.Iperf3
	}
	return out
}

// ProviderNames lists the enabled providers in a stable order, ookla first
func (c Config) ProviderNames() []string {
	var out []string
	for _, name := range []string{Ookla, Cloudflare, LibreSpeed, Iperf3} {
		if _, ok := c.Providers()[name]; ok {
			out = append(out, name)
		}
	}
	return out
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	conf, err := config.NewParser[Config]().WithExtractors(
		config.NewEnvExtractor[Config](),
		notificationExtractor{},
	).Parse()
	if err != nil {
		return nil, fmt.Errorf("parse env: %w", err)
	}

	if conf.App.UIURL == "" {
		conf.App.UIURL = conf.App.URL
	}

	log.Setup(log.SlogLevel(conf.LogLevel))

	if !conf.AcceptUELA {
		return nil, fmt.Errorf("must accep eula")
	}
	if !slices.Contains([]string{"sqlite", "postgres"}, conf.Database.Driver) {
		return nil, fmt.Errorf("unknown db driver %s", conf.Database.Driver)
	}
	if conf.Iperf3.Enabled && len(conf.Iperf3.Host) == 0 {
		return nil, fmt.Errorf("iperf3 needs IPERF3_HOST: the iperf3 server to test against")
	}
	for name, p := range conf.Providers() {
		if p.Schedule != "" && !gronx.IsValid(p.Schedule) {
			return nil, fmt.Errorf("invalid %s cron schedule %s", name, p.Schedule)
		}
	}
	if !gronx.IsValid(conf.Schedule) {
		return nil, fmt.Errorf("invalid cron schedule %s", conf.Schedule)
	}
	if err := conf.Auth.vaildate(); err != nil {
		return nil, err
	}
	if healthcheck := os.Getenv("NOTIFICATIONS_HEALTHCHECKS"); healthcheck != "" {
		conf.Notifications = append(conf.Notifications, Notification{
			Kind:   Healthcheck,
			Phases: []NotificationPhase{PreRun, PostRun},
			URL:    healthcheck,
		})
	}
	if err := conf.Weather.validate(); err != nil {
		return nil, fmt.Errorf("invalid weather config: %w", err)
	}

	return &conf, nil
}
