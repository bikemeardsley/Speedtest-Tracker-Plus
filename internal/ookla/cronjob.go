package ookla

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/uuid"
	"github.com/italypaleale/francis/builtin/cronjob"
	"github.com/italypaleale/francis/builtin/workflow"
)

type resultCreator interface {
	CreateFor(context.Context, string) (*results.Result, error)
	Delete(context.Context, uuid.UUID) error
}

type worflowRunner interface {
	Start(context.Context, any, ...workflow.StartOption) (string, bool, error)
}

func newTestCronjob(
	repo resultCreator,
	runner worflowRunner,
	schedule string,
	provider string,
) (*cronjob.CronJob, error) {
	// ookla keeps upstream's job name so its existing schedule state carries over
	name := "speedtest"
	if provider != "ookla" {
		name = "speedtest-" + provider
	}
	job, err := cronjob.New(
		name,
		cronjob.WithCron(schedule),
		cronjob.WithJob(runScheduleTest(repo, runner, provider)),
	)
	if err != nil {
		return nil, fmt.Errorf("build speedtest cronjob: %w", err)
	}
	return job, nil
}

func runScheduleTest(
	repo resultCreator,
	runner worflowRunner,
	provider string,
) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		slog.InfoContext(ctx, "triggering scheduled speedtest", "provider", provider)

		result, err := repo.CreateFor(ctx, provider)
		if err != nil {
			return fmt.Errorf("create initial result record: %w", err)
		}

		if _, _, err := runner.Start(
			ctx,
			RunWorkflow{
				Result: *result,
			},
			workflow.WithInstanceID(result.ID.String()),
		); err != nil {
			_ = repo.Delete(ctx, result.ID)
			return fmt.Errorf("start workflow: %w", err)
		}

		return nil
	}
}
