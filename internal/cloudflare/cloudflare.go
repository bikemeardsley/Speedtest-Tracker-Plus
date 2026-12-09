// Package cloudflare runs speedtests against speed.cloudflare.com, the same endpoints its web test uses
package cloudflare

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/henrywhitaker3/windowframe/v2/tracing"
	"gorm.io/datatypes"
)

const (
	defaultBaseURL = "https://speed.cloudflare.com"
	// Cloudflare refuses single downloads much over 25MB
	downloadChunk = 25_000_000
	uploadChunk   = 10_000_000
	latencyProbes = 20
)

type Cloudflare struct {
	baseURL  string
	client   *http.Client
	duration time.Duration
	streams  int
}

func New() *Cloudflare {
	return &Cloudflare{
		baseURL:  defaultBaseURL,
		client:   &http.Client{},
		duration: 10 * time.Second,
		streams:  6,
	}
}

// PickServer returns 0: Cloudflare routes to the nearest data centre itself
func (c *Cloudflare) PickServer(context.Context) (int, error) {
	return 0, nil
}

func (c *Cloudflare) Run(ctx context.Context, _ int, result *results.Result) error {
	ctx, span := tracing.NewSpan(ctx, "Run cloudflare speedtest")
	defer span.End()

	latency, jitter, colo, err := c.latency(ctx)
	if err != nil {
		return fmt.Errorf("measure latency: %w", err)
	}
	down, err := c.throughput(ctx, c.download)
	if err != nil {
		return fmt.Errorf("measure download: %w", err)
	}
	up, err := c.throughput(ctx, c.upload)
	if err != nil {
		return fmt.Errorf("measure upload: %w", err)
	}

	name := "Cloudflare"
	if colo != "" {
		name += " " + colo
	}
	host := strings.TrimPrefix(c.baseURL, "https://")

	output := results.SpeedtestOutput{
		Type:      "cloudflare",
		Timestamp: time.Now(),
		Ping:      results.Ping{Latency: latency, Jitter: jitter},
		Download:  down,
		Upload:    up,
		Server:    &results.Server{Name: name, Host: host, Location: colo},
	}

	result.Ping = new(latency)
	result.Download = new(int64(down.Bandwidth))
	result.Upload = new(int64(up.Bandwidth))
	result.ServerName = new(name)
	result.ServerHost = new(host)
	result.Complete = true
	result.Raw = new(datatypes.NewJSONType(output))
	return nil
}

var serverTimingDur = regexp.MustCompile(`dur=([0-9.]+)`)

// latency times empty downloads on a warm connection, less the time Cloudflare reports spending on them
func (c *Cloudflare) latency(ctx context.Context) (median, jitter float64, colo string, err error) {
	var samples []float64
	// the first probe pays for DNS, TCP and TLS, so it is dropped
	for i := range latencyProbes + 1 {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/__down?bytes=0", nil)
		if err != nil {
			return 0, 0, "", err
		}
		start := time.Now()
		resp, err := c.client.Do(req)
		if err != nil {
			return 0, 0, "", err
		}
		ttfb := float64(time.Since(start).Microseconds()) / 1000
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return 0, 0, "", refused(resp.StatusCode)
		}
		if ray := resp.Header.Get("CF-RAY"); strings.Contains(ray, "-") {
			colo = ray[strings.LastIndex(ray, "-")+1:]
		}
		if i == 0 {
			continue
		}
		samples = append(samples, ttfb-serverTime(resp.Header, ttfb))
	}

	for i := 1; i < len(samples); i++ {
		d := samples[i] - samples[i-1]
		if d < 0 {
			d = -d
		}
		jitter += d
	}
	jitter /= float64(len(samples) - 1)

	slices.Sort(samples)
	// microsecond precision, as Ookla reports; float sums otherwise leave long tails
	round := func(v float64) float64 { return math.Round(v*1000) / 1000 }
	return round(samples[len(samples)/2]), round(jitter), colo, nil
}

// serverTime sums every Server-Timing dur (edge and worker today): measured against
// Cloudflare's own TCP RTT, TTFB less the sum matches it and TTFB less the first does not
func serverTime(h http.Header, ttfb float64) float64 {
	var total float64
	for _, v := range h.Values("Server-Timing") {
		for _, m := range serverTimingDur.FindAllStringSubmatch(v, -1) {
			if dur, err := strconv.ParseFloat(m[1], 64); err == nil {
				total += dur
			}
		}
	}
	if total >= ttfb {
		return 0
	}
	return total
}

// throughput runs transfer on several connections at once until the test duration is up
// ponytail: no warm-up window, so TCP slow start is counted; a longer duration dilutes it
func (c *Cloudflare) throughput(
	ctx context.Context,
	transfer func(context.Context, *atomic.Int64) error,
) (results.Measurement, error) {
	ctx, cancel := context.WithTimeout(ctx, c.duration)
	defer cancel()

	var (
		total    atomic.Int64
		wg       sync.WaitGroup
		mu       sync.Mutex
		firstErr error
	)
	start := time.Now()
	for range c.streams {
		wg.Go(func() {
			for ctx.Err() == nil {
				if err := transfer(ctx, &total); err != nil && ctx.Err() == nil {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					mu.Unlock()
					cancel()
				}
			}
		})
	}
	wg.Wait()
	elapsed := time.Since(start)

	if firstErr != nil {
		return results.Measurement{}, firstErr
	}
	bytes := total.Load()
	return results.Measurement{
		Bandwidth: int(float64(bytes) / elapsed.Seconds()),
		Bytes:     int(bytes),
		Elapsed:   int(elapsed.Milliseconds()),
	}, nil
}

func (c *Cloudflare) download(ctx context.Context, total *atomic.Int64) error {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("%s/__down?bytes=%d", c.baseURL, downloadChunk),
		nil,
	)
	if err != nil {
		return err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return refused(resp.StatusCode)
	}
	_, err = io.Copy(counter{total}, resp.Body)
	return err
}

func (c *Cloudflare) upload(ctx context.Context, total *atomic.Int64) error {
	body := &countingReader{r: io.LimitReader(zeros{}, uploadChunk), total: total}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/__up", body)
	if err != nil {
		return err
	}
	req.ContentLength = uploadChunk
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		return refused(resp.StatusCode)
	}
	return nil
}

func refused(status int) error {
	if status == http.StatusForbidden || status == http.StatusTooManyRequests {
		return fmt.Errorf("cloudflare refused the test (HTTP %d): tests too often are rate limited", status)
	}
	return errors.New("cloudflare returned HTTP " + strconv.Itoa(status))
}

type counter struct{ total *atomic.Int64 }

func (c counter) Write(p []byte) (int, error) {
	c.total.Add(int64(len(p)))
	return len(p), nil
}

type countingReader struct {
	r     io.Reader
	total *atomic.Int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.total.Add(int64(n))
	return n, err
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}
