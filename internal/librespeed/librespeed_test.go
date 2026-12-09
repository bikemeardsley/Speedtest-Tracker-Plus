package librespeed

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	raw := []byte(`[{"timestamp":"2026-12-09T12:00:00Z",
		"server":{"name":"Amsterdam, Netherlands (Clouvider)","url":"https://ams.speedtest.clouvider.net/backend"},
		"client":{"ip":"1.2.3.4","org":"AS4181 TDS TELECOM"},
		"bytes_sent":1000,"bytes_received":2000,
		"ping":12.5,"jitter":1.25,"upload":80,"download":600,"share":""}]`)

	out, err := parse(raw)
	require.NoError(t, err)
	require.Equal(t, "librespeed", out.Type)
	require.Equal(t, 12.5, out.Ping.Latency)
	// 600 Mbit/s is 75 MB/s
	require.Equal(t, 75_000_000, out.Download.Bandwidth)
	require.Equal(t, 10_000_000, out.Upload.Bandwidth)
	require.Equal(t, 2000, out.Download.Bytes)
	require.Equal(t, "Amsterdam, Netherlands (Clouvider)", out.Server.Name)
	require.Equal(t, "AS4181 TDS TELECOM", *out.Isp)
	require.Nil(t, out.Result)

	_, err = parse([]byte(`[]`))
	require.Error(t, err)
}
