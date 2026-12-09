package cloudflare

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/results"
	"github.com/stretchr/testify/require"
)

func fakeServer(t *testing.T, downStatus int) *Cloudflare {
	mux := http.NewServeMux()
	mux.HandleFunc("/__down", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("CF-RAY", "a675f317abfc94e6-MSP")
		w.Header().Set("Server-Timing", "cfSpeedEdge;dur=1")
		n, _ := strconv.Atoi(r.URL.Query().Get("bytes"))
		if n > 0 && downStatus != http.StatusOK {
			w.WriteHeader(downStatus)
			return
		}
		_, _ = w.Write(make([]byte, n))
	})
	mux.HandleFunc("/__up", func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	return &Cloudflare{
		baseURL:  srv.URL,
		client:   srv.Client(),
		duration: 300 * time.Millisecond,
		streams:  2,
	}
}

func TestRun(t *testing.T) {
	c := fakeServer(t, http.StatusOK)
	var result results.Result
	require.NoError(t, c.Run(t.Context(), 0, &result))

	require.True(t, result.Complete)
	require.Positive(t, *result.Download)
	require.Positive(t, *result.Upload)
	require.GreaterOrEqual(t, *result.Ping, 0.0)
	require.Equal(t, "Cloudflare MSP", *result.ServerName)

	raw := result.Raw.Data()
	require.Equal(t, "cloudflare", raw.Type)
	require.Positive(t, raw.Download.Bytes)
	// bandwidth is bytes per second over the measured time
	require.InDelta(t,
		float64(raw.Download.Bytes)/(float64(raw.Download.Elapsed)/1000),
		float64(raw.Download.Bandwidth),
		float64(raw.Download.Bandwidth)*0.05,
	)
}

func TestServerTime(t *testing.T) {
	h := http.Header{}
	h.Add("Server-Timing", "cfSpeedEdge;dur=10, cfSpeedWorker;dur=36")
	h.Add("Server-Timing", `cfL4;desc="?proto=TCP&rtt=15626"`)
	require.Equal(t, 46.0, serverTime(h, 65))
	// never more than the whole request took
	require.Equal(t, 0.0, serverTime(h, 40))
}

func TestRunRateLimited(t *testing.T) {
	c := fakeServer(t, http.StatusTooManyRequests)
	var result results.Result
	err := c.Run(t.Context(), 0, &result)
	require.ErrorContains(t, err, "rate limited")
}
