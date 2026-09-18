package main

import (
	"testing"
	"time"
)

func TestStaleDecision(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name, state string
		age         time.Duration
		want        bool
	}{{"old checkout", "checkout", 2 * time.Hour, true}, {"fresh fulfillment", "fulfillment", 30 * time.Minute, false}, {"old shipped", "shipped", 4 * time.Hour, false}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := Order{"x", tt.state, now.Add(-tt.age)}
			if got := stale(o, now, time.Hour); got != tt.want {
				t.Fatalf("got %v want %v", got, tt.want)
			}
		})
	}
}
