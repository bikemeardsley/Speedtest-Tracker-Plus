package speedtest

import (
	"context"
	"net/http"
	"slices"
	"time"

	authapi "github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/api/auth"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/ookla"
	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/http/handlers"
	"github.com/henrywhitaker3/windowframe/v2/http/httperrors"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/italypaleale/francis/builtin/workflow"
	"github.com/labstack/echo/v5"
)

type resultCreator interface {
	CreateFor(context.Context, string) (*results.Result, error)
	Delete(context.Context, uuid.UUID) error
}

type worflowRunner interface {
	Start(context.Context, any, ...workflow.StartOption) (string, bool, error)
}

type rateLimiter interface {
	Allow(context.Context, string) (bool, time.Duration, error)
}

type runHandler struct {
	repo      resultCreator
	workflow  worflowRunner
	limiter   rateLimiter
	providers []string
}

// AllProviders runs every enabled provider, one after another
const AllProviders = "all"

type RunRequest struct {
	Provider string `json:"provider,omitempty" description:"The speedtest provider to run: ookla when empty, all for every enabled provider"`
}

type RunResponse struct {
	// ID is the last test started; with all providers it finishes last
	ID  uuid.UUID   `json:"id"`
	IDs []uuid.UUID `json:"ids"`
}

func (r *runHandler) Handler() handlers.Handler[RunRequest, RunResponse] {
	return func(c *echo.Context, req RunRequest) (*RunResponse, error) {
		ctx, span := tracing.NewSpan(c.Request().Context(), "Run speedtest")
		defer span.End()

		providers := []string{req.Provider}
		if req.Provider == AllProviders {
			providers = r.providers
		}
		if req.Provider != "" && req.Provider != AllProviders && !slices.Contains(r.providers, req.Provider) {
			return nil, echo.NewHTTPError(
				http.StatusUnprocessableEntity,
				"provider "+req.Provider+" is not enabled",
			)
		}

		limitCtx, span := tracing.NewSpan(ctx, "Check rate limiter")
		defer span.End()
		if allowed, _, err := r.limiter.Allow(limitCtx, "test"); err != nil || !allowed {
			return nil, echo.ErrTooManyRequests
		}
		span.End()

		runCtx, span := tracing.NewSpan(ctx, "Start speedtest workflow")
		defer span.End()

		// the workflow runs tests one at a time, so these queue rather than compete
		resp := &RunResponse{IDs: []uuid.UUID{}}
		for _, provider := range providers {
			result, err := r.repo.CreateFor(runCtx, provider)
			if err != nil {
				return nil, httperrors.Stack(err)
			}
			if _, _, err := r.workflow.Start(
				runCtx,
				ookla.RunWorkflow{
					Result: *result,
				},
				workflow.WithInstanceID(result.ID.String()),
			); err != nil {
				_ = r.repo.Delete(ctx, result.ID)
				return nil, httperrors.Stack(err)
			}
			resp.ID = result.ID
			resp.IDs = append(resp.IDs, result.ID)
		}
		span.End()

		return resp, nil
	}
}

func (r *runHandler) Middleware() []echo.MiddlewareFunc {
	return nil
}

func (r *runHandler) Metadata() handlers.Metadata {
	return handlers.Metadata{
		Name:         "Run speedtest",
		Tag:          "Speedtest",
		ID:           new("run"),
		Method:       http.MethodPost,
		Path:         "/v1/speedtest/run",
		Code:         http.StatusOK,
		Description:  "Run a new speedtest",
		GenerateSpec: true,
		Auths: []handlers.Auth{
			{
				Enabled: true,
				Name:    authapi.APITokenSecurityScheme,
			},
			{
				Enabled: true,
				Name:    authapi.SessionSecurityScheme,
			},
		},
	}
}
