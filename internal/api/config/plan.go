package config

import (
	"context"
	"net/http"

	authapi "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/plan"
	"github.com/henrywhitaker3/windowframe/v2/http/handlers"
	"github.com/henrywhitaker3/windowframe/v2/http/httperrors"
	"github.com/labstack/echo/v5"
)

type planStore interface {
	Get(context.Context) (plan.Plan, error)
	Set(context.Context, plan.Plan) error
}

type setPlanHandler struct {
	store planStore
}

type SetPlanRequest struct {
	Download float64 `json:"download" validate:"gte=0" description:"Promised download speed in Mbit/s, 0 to unset"`
	Upload   float64 `json:"upload"   validate:"gte=0" description:"Promised upload speed in Mbit/s, 0 to unset"`
}

func (h *setPlanHandler) Handler() handlers.Handler[SetPlanRequest, PlanResponse] {
	return func(c *echo.Context, req SetPlanRequest) (*PlanResponse, error) {
		if req.Download < 0 || req.Upload < 0 {
			return nil, echo.NewHTTPError(http.StatusUnprocessableEntity, "speeds cannot be negative")
		}
		if err := h.store.Set(c.Request().Context(), plan.Plan{
			Download: req.Download,
			Upload:   req.Upload,
		}); err != nil {
			return nil, httperrors.Stack(err)
		}
		return &PlanResponse{Download: req.Download, Upload: req.Upload}, nil
	}
}

func (h *setPlanHandler) Middleware() []echo.MiddlewareFunc {
	return nil
}

func (h *setPlanHandler) Metadata() handlers.Metadata {
	return handlers.Metadata{
		Name:         "Set plan",
		ID:           new("setPlan"),
		Code:         http.StatusOK,
		Description:  "Set the internet plan's promised speeds",
		Method:       http.MethodPut,
		Path:         "/v1/config/plan",
		GenerateSpec: true,
		Tag:          "Config",
		Auths: []handlers.Auth{
			{
				Enabled: true,
				Name:    authapi.SessionSecurityScheme,
			},
		},
	}
}
