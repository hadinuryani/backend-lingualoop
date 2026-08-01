package dateutil

import (
	"testing"
	"time"
)

func TestWeekdayID_AllDays(t *testing.T) {
	tests := []struct {
		day  time.Weekday
		want string
	}{
		{time.Sunday, "Minggu"},
		{time.Monday, "Senin"},
		{time.Tuesday, "Selasa"},
		{time.Wednesday, "Rabu"},
		{time.Thursday, "Kamis"},
		{time.Friday, "Jumat"},
		{time.Saturday, "Sabtu"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := WeekdayID(tt.day)
			if got != tt.want {
				t.Errorf("WeekdayID(%v) = %q, want %q", tt.day, got, tt.want)
			}
		})
	}
}

func TestWeekdayID_InvalidDay(t *testing.T) {
	got := WeekdayID(time.Weekday(99))
	if got != "" {
		t.Errorf("WeekdayID(99) = %q, want empty string", got)
	}
}
