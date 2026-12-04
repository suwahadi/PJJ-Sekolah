package backup

import (
	"testing"
	"time"
)

func TestLastSlot(t *testing.T) {
	loc := time.FixedZone("WIB", 7*3600)
	now := time.Date(2026, 12, 7, 9, 0, 0, 0, loc)
	cases := []struct {
		frequency, weekday, at string
		want                   time.Time
	}{
		{"daily", "sunday", "01:00", time.Date(2026, 12, 7, 1, 0, 0, 0, loc)},
		{"daily", "sunday", "10:00", time.Date(2026, 12, 6, 10, 0, 0, 0, loc)},
		{"weekly", "sunday", "01:00", time.Date(2026, 12, 6, 1, 0, 0, 0, loc)},
		{"weekly", "monday", "08:59", time.Date(2026, 12, 7, 8, 59, 0, 0, loc)},
		{"weekly", "monday", "09:01", time.Date(2026, 11, 30, 9, 1, 0, 0, loc)},
	}
	for _, c := range cases {
		got, ok := lastSlot(now, c.frequency, c.weekday, c.at)
		if !ok || !got.Equal(c.want) {
			t.Fatalf("%s %s %s: got %v want %v", c.frequency, c.weekday, c.at, got, c.want)
		}
	}
	if _, ok := lastSlot(now, "weekly", "someday", "01:00"); ok {
		t.Fatal("unknown weekday must not produce a slot")
	}
}
