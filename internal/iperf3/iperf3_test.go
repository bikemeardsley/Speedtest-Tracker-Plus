package iperf3

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	raw := []byte(`{"end":{
		"streams":[{"sender":{"mean_rtt":1000}},{"sender":{"mean_rtt":3000}}],
		"sum_received":{"seconds":10.0,"bytes":1175000000,"bits_per_second":940000000}}}`)

	out, err := parse(raw)
	require.NoError(t, err)
	// 940 Mbit/s is 117.5 MB/s
	require.Equal(t, 117_500_000, out.measurement.Bandwidth)
	require.Equal(t, 1_175_000_000, out.measurement.Bytes)
	require.Equal(t, 10_000, out.measurement.Elapsed)
	// the mean of the streams' RTTs, microseconds to milliseconds
	require.Equal(t, 2.0, out.rttMillis)

	_, err = parse([]byte(`{"error":"unable to connect to server: Connection refused"}`))
	require.ErrorContains(t, err, "Connection refused")
}
