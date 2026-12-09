// Package iperf3 measures throughput to an iperf3 server you run yourself, such as a PC on the LAN or a VPS
package iperf3

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net"
	"os/exec"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"gorm.io/datatypes"
)

// Binary is where the image puts the static iperf3
const Binary = "/iperf3"

type Iperf3 struct {
	binary  string
	hosts   []string
	streams int
	seconds int
}

func New(hosts []string) *Iperf3 {
	return &Iperf3{binary: Binary, hosts: hosts, streams: 4, seconds: 10}
}

// PickServer picks one of the configured hosts by index
func (i *Iperf3) PickServer(context.Context) (int, error) {
	if len(i.hosts) == 0 {
		return 0, fmt.Errorf("no iperf3 host configured")
	}
	return rand.Intn(len(i.hosts)), nil
}

func (i *Iperf3) Run(ctx context.Context, server int, result *results.Result) error {
	ctx, span := tracing.NewSpan(ctx, "Run iperf3 speedtest")
	defer span.End()

	if server < 0 || server >= len(i.hosts) {
		return fmt.Errorf("no iperf3 host %d", server)
	}
	host := i.hosts[server]

	// an iperf3 server takes one test at a time, so download and upload run in turn
	down, err := i.run(ctx, host, true)
	if err != nil {
		return fmt.Errorf("download: %w", err)
	}
	up, err := i.run(ctx, host, false)
	if err != nil {
		return fmt.Errorf("upload: %w", err)
	}

	output := results.SpeedtestOutput{
		Type:      "iperf3",
		Timestamp: time.Now(),
		// the client sends on upload, so only that run knows the TCP round trip
		Ping:     results.Ping{Latency: up.rttMillis},
		Download: down.measurement,
		Upload:   up.measurement,
		Server:   &results.Server{Name: host, Host: host},
	}

	result.Ping = new(up.rttMillis)
	result.Download = new(int64(down.measurement.Bandwidth))
	result.Upload = new(int64(up.measurement.Bandwidth))
	result.ServerName = new(host)
	result.ServerHost = new(host)
	result.Complete = true
	result.Raw = new(datatypes.NewJSONType(output))
	return nil
}

type run struct {
	measurement results.Measurement
	rttMillis   float64
}

func (i *Iperf3) run(ctx context.Context, host string, reverse bool) (run, error) {
	args := []string{"--json", "-P", fmt.Sprint(i.streams), "-t", fmt.Sprint(i.seconds)}
	if h, port, err := net.SplitHostPort(host); err == nil {
		args = append(args, "-c", h, "-p", port)
	} else {
		args = append(args, "-c", host)
	}
	if reverse {
		args = append(args, "-R")
	}

	// iperf3 still prints its JSON, with an error field, when it exits non-zero
	raw, execErr := exec.CommandContext(ctx, i.binary, args...).Output()
	out, err := parse(raw)
	if err != nil {
		if execErr != nil {
			return run{}, fmt.Errorf("run iperf3: %w", execErr)
		}
		return run{}, err
	}
	return out, nil
}

type report struct {
	End struct {
		Streams []struct {
			Sender struct {
				// MeanRTT is in microseconds, and only on the sending side
				MeanRTT int `json:"mean_rtt"`
			} `json:"sender"`
		} `json:"streams"`
		SumReceived struct {
			Seconds       float64 `json:"seconds"`
			Bytes         int     `json:"bytes"`
			BitsPerSecond float64 `json:"bits_per_second"`
		} `json:"sum_received"`
	} `json:"end"`
	Error string `json:"error"`
}

// parse reads what the receiving side got, which is the throughput that actually arrived
func parse(raw []byte) (run, error) {
	var r report
	if err := json.Unmarshal(raw, &r); err != nil {
		return run{}, fmt.Errorf("unmarshal iperf3 output: %w", err)
	}
	if r.Error != "" {
		return run{}, fmt.Errorf("iperf3: %s", r.Error)
	}

	var rtt float64
	if n := len(r.End.Streams); n > 0 {
		for _, s := range r.End.Streams {
			rtt += float64(s.Sender.MeanRTT)
		}
		rtt = rtt / float64(n) / 1000
	}

	sum := r.End.SumReceived
	return run{
		measurement: results.Measurement{
			Bandwidth: int(sum.BitsPerSecond / 8),
			Bytes:     sum.Bytes,
			Elapsed:   int(sum.Seconds * 1000),
		},
		rttMillis: rtt,
	}, nil
}
