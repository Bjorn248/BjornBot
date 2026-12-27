package main

import (
	"testing"
	"time"

	"github.com/nicklaw5/helix/v2"
)

func TestUptimeMessage(t *testing.T) {
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)
	if got := uptimeMessage(nil, now); got != "Stream is currently offline" {
		t.Errorf("offline message = %q", got)
	}

	for _, tt := range []struct {
		elapsed time.Duration
		want    string
	}{
		{500 * time.Millisecond, "Stream Uptime: 0s\n"},
		{5 * time.Second, "Stream Uptime: 5s\n"},
		{5999 * time.Millisecond, "Stream Uptime: 5s\n"},
		{time.Hour + 2*time.Minute + 3*time.Second, "Stream Uptime: 1h2m3s\n"},
	} {
		streams := []helix.Stream{{StartedAt: now.Add(-tt.elapsed)}}
		if got := uptimeMessage(streams, now); got != tt.want {
			t.Errorf("elapsed %s: got %q, want %q", tt.elapsed, got, tt.want)
		}
	}
}
