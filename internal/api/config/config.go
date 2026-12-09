// Package config
package config

import (
	"net/http"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/config"
	"github.com/henrywhitaker3/windowframe/v2/http/handlers"
	"github.com/henrywhitaker3/windowframe/v2/http/httperrors"
	"github.com/labstack/echo/v5"
)

type configHandler struct {
	conf  config.Config
	plans planStore
}

type AuthResponse struct {
	Enabled    bool   `json:"enabled"`
	AdminGroup string `json:"admin_group"`
}

type HistoricalWeatherResponse struct {
	Enabled  bool   `json:"enabled"`
	Provider string `json:"provider"`
}

type WeatherResponse struct {
	Enabled    bool                      `json:"enabled"`
	Provider   string                    `json:"provider"`
	Longitude  *float64                  `json:"longitude"`
	Latitude   *float64                  `json:"latitude"`
	Historical HistoricalWeatherResponse `json:"historical"`
}

type ConfigResponse struct {
	Auth     AuthResponse    `json:"auth"`
	Schedule string          `json:"schedule"`
	ServerID []int           `json:"server_id"`
	Weather  WeatherResponse `json:"weather"`
	// Providers are the enabled speedtest providers, ookla first
	Providers []ProviderResponse `json:"providers"`
	// Plan is the plan's promised speed in Mbit/s, 0 when not configured
	Plan PlanResponse `json:"plan"`
}

type PlanResponse struct {
	Download float64 `json:"download"`
	Upload   float64 `json:"upload"`
}

type ProviderResponse struct {
	Name string `json:"name"`
	// Schedule is the provider's cron schedule, empty when it only runs on demand
	Schedule string `json:"schedule"`
}

func (h *configHandler) Handler() handlers.Handler[any, ConfigResponse] {
	return func(c *echo.Context, req any) (*ConfigResponse, error) {
		resp := &ConfigResponse{
			Auth: AuthResponse{
				Enabled:    h.conf.Auth.Enabled,
				AdminGroup: h.conf.Auth.AdminGroup,
			},
			Schedule:  h.conf.Schedule,
			ServerID:  h.conf.Server,
			Providers: []ProviderResponse{},
			Weather: WeatherResponse{
				Enabled:   h.conf.Weather.Enabled,
				Provider:  h.conf.Weather.Provider,
				Longitude: new(h.conf.Weather.Longitude),
				Latitude:  new(h.conf.Weather.Latitude),
				Historical: HistoricalWeatherResponse{
					Enabled:  h.conf.Weather.Historical.Enabled,
					Provider: h.conf.Weather.Historical.Provider,
				},
			},
		}
		if h.plans != nil {
			p, err := h.plans.Get(c.Request().Context())
			if err != nil {
				return nil, httperrors.Stack(err)
			}
			resp.Plan = PlanResponse{Download: p.Download, Upload: p.Upload}
		}

		providers := h.conf.Providers()
		for _, name := range h.conf.ProviderNames() {
			resp.Providers = append(resp.Providers, ProviderResponse{
				Name:     name,
				Schedule: providers[name].Schedule,
			})
		}

		if !auth.IsAuthenticated(c) {
			resp.ServerID = nil
			resp.Weather.Latitude = nil
			resp.Weather.Longitude = nil
		}

		return resp, nil
	}
}

func (h *configHandler) Middleware() []echo.MiddlewareFunc {
	return nil
}

func (h *configHandler) Metadata() handlers.Metadata {
	return handlers.Metadata{
		Name:         "Config",
		Tag:          "Config",
		ID:           new("getConfig"),
		Path:         "/v1/config",
		Method:       http.MethodGet,
		Code:         http.StatusOK,
		Description:  "Get the app config",
		GenerateSpec: true,
	}
}
