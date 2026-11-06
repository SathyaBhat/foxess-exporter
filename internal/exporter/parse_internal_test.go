package exporter

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseHistoryTime(t *testing.T) {
	cases := []struct {
		in   string
		want time.Time
	}{
		// Format returned by the FoxESS history API (observed 2026-11).
		{"2026-11-03 11:03:50 AEDT+1100", time.Date(2026, 11, 3, 0, 3, 50, 0, time.UTC)},
		{"2026-07-03 11:03:50 AEST+1000", time.Date(2026, 7, 3, 1, 3, 50, 0, time.UTC)},
		{"2026-11-03 11:03:50 ACDT+1030", time.Date(2026, 11, 3, 0, 33, 50, 0, time.UTC)},
		{"2026-11-03 11:03:50 GMT+0000", time.Date(2026, 11, 3, 11, 3, 50, 0, time.UTC)},
		{"2026-11-03 11:03:50 EST-0500", time.Date(2026, 11, 3, 16, 3, 50, 0, time.UTC)},
		{"2026-11-03 11:03:50 GMT+08:00", time.Date(2026, 11, 3, 3, 3, 50, 0, time.UTC)},
		{"2026-11-03 11:03:50 +0800", time.Date(2026, 11, 3, 3, 3, 50, 0, time.UTC)},
		// Legacy format with no zone: treated as UTC.
		{"2024-01-12 10:05:00", time.Date(2024, 1, 12, 10, 5, 0, 0, time.UTC)},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			got, err := parseHistoryTime(tc.in)
			require.NoError(t, err)
			assert.True(t, tc.want.Equal(got), "got %s, want %s", got, tc.want)
			assert.Equal(t, time.UTC, got.Location())
		})
	}
}

func TestParseHistoryTime_Invalid(t *testing.T) {
	for _, in := range []string{
		"",
		"NOT A VALID TIME",
		"2026-11-03 11:03:50 AEDT", // zone abbreviation without offset is ambiguous
		"2026-11-03 11:03:50 +11",
		"2026-13-03 11:03:50 AEDT+1100",
	} {
		t.Run(in, func(t *testing.T) {
			_, err := parseHistoryTime(in)
			assert.Error(t, err)
		})
	}
}
