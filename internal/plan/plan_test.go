package plan

import (
	"testing"

	"github.com/henrywhitaker3/Speedtest-Tracker/v2/internal/database"
	"github.com/stretchr/testify/require"
)

func TestGetSet(t *testing.T) {
	db, err := database.Sqlite(":memory:")
	require.NoError(t, err)
	require.NoError(t, Register(db))
	repo := NewRepo(db)

	got, err := repo.Get(t.Context())
	require.NoError(t, err)
	require.Equal(t, Plan{}, got, "an unset plan reads as zero")

	require.NoError(t, repo.Set(t.Context(), Plan{Download: 600, Upload: 600}))
	require.NoError(t, repo.Set(t.Context(), Plan{Download: 1000, Upload: 500}))

	got, err = repo.Get(t.Context())
	require.NoError(t, err)
	require.Equal(t, 1000.0, got.Download, "saving again replaces the one plan")
	require.Equal(t, 500.0, got.Upload)
}
