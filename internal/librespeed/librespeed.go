// Package librespeed runs speedtests with the official LibreSpeed CLI against its public servers
package librespeed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os/exec"
	"strconv"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"gorm.io/datatypes"
)

// Binary is where the image puts librespeed-cli
const Binary = "/librespeed-cli"

type LibreSpeed struct {
	binary  string
	servers []int
}

func New(servers []int) *LibreSpeed {
	return &LibreSpeed{binary: Binary, servers: servers}
}

// PickServer picks one of the configured servers, or 0 to let the CLI choose the fastest
func (l *LibreSpeed) PickServer(context.Context) (int, error) {
	if len(l.servers) == 0 {
		return 0, nil
	}
	return l.servers[rand.Intn(len(l.servers))], nil
}

func (l *LibreSpeed) Run(ctx context.Context, server int, result *results.Result) error {
	ctx, span := tracing.NewSpan(ctx, "Run librespeed speedtest")
	defer span.End()

	// ICMP needs privileges the container does not have; HTTP pings work everywhere
	args := []string{"--json", "--no-icmp"}
	if server != 0 {
		args = append(args, "--server", strconv.Itoa(server))
	}
	raw, err := exec.CommandContext(ctx, l.binary, args...).Output()
	if err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			err = fmt.Errorf("%w: %s", err, string(exitErr.Stderr))
		}
		return fmt.Errorf("run librespeed-cli: %w", err)
	}

	output, err := parse(raw)
	if err != nil {
		return err
	}

	result.Ping = new(output.Ping.Latency)
	result.Download = new(int64(output.Download.Bandwidth))
	result.Upload = new(int64(output.Upload.Bandwidth))
	if server != 0 {
		result.ServerID = new(server)
	}
	result.ServerName = new(output.Server.Name)
	result.ServerHost = new(output.Server.Host)
	if output.Result != nil && output.Result.URL != "" {
		result.URL = new(output.Result.URL)
	}
	result.Complete = true
	result.Raw = new(datatypes.NewJSONType(output))
	return nil
}

type report struct {
	Timestamp     time.Time `json:"timestamp"`
	Server        struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"server"`
	Client struct {
		Org string `json:"org"`
	} `json:"client"`
	BytesSent     int     `json:"bytes_sent"`
	BytesReceived int     `json:"bytes_received"`
	Ping          float64 `json:"ping"`
	Jitter        float64 `json:"jitter"`
	// Upload and Download are in Mbit/s
	Upload   float64 `json:"upload"`
	Download float64 `json:"download"`
	Share    string  `json:"share"`
}

// parse turns the CLI's JSON report (an array of one) into the app's result shape
func parse(raw []byte) (results.SpeedtestOutput, error) {
	var reports []report
	if err := json.Unmarshal(raw, &reports); err != nil {
		return results.SpeedtestOutput{}, fmt.Errorf("unmarshal librespeed output: %w", err)
	}
	if len(reports) == 0 {
		return results.SpeedtestOutput{}, fmt.Errorf("librespeed returned no result")
	}
	r := reports[0]

	out := results.SpeedtestOutput{
		Type:      "librespeed",
		Timestamp: r.Timestamp,
		Ping:      results.Ping{Latency: r.Ping, Jitter: r.Jitter},
		Download: results.Measurement{
			Bandwidth: mbitToBytes(r.Download),
			Bytes:     r.BytesReceived,
		},
		Upload: results.Measurement{
			Bandwidth: mbitToBytes(r.Upload),
			Bytes:     r.BytesSent,
		},
		Server: &results.Server{Name: r.Server.Name, Host: r.Server.URL},
	}
	if r.Client.Org != "" {
		out.Isp = new(r.Client.Org)
	}
	if r.Share != "" {
		out.Result = &results.OoklaResult{URL: r.Share}
	}
	return out, nil
}

// mbitToBytes converts Mbit/s to bytes/s, the unit results are stored in
func mbitToBytes(mbit float64) int {
	return int(mbit * 1_000_000 / 8)
}
