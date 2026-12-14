package dateutil

import (
	"errors"
	"fmt"
	"time"
)

// JakartaLocation mengembalikan timezone Asia/Jakarta dengan fallback fixed zone WIB (+07:00).
func JakartaLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loc
}

// FormatPeriodTime memformat rentang waktu mulai dan selesai menjadi "HH:MM - HH:MM".
func FormatPeriodTime(start, end time.Time) string {
	if start.IsZero() || end.IsZero() {
		return ""
	}
	return fmt.Sprintf("%s - %s", start.Format("15:04"), end.Format("15:04"))
}

// BuildPeriodWindow menghitung waktu mulai & selesai satu jam pelajaran pada tanggal now.
func BuildPeriodWindow(
	loc *time.Location,
	startTimeStr string,
	periodsPerDay, periodDuration, period int,
	now time.Time,
) (time.Time, time.Time, error) {
	if period <= 0 {
		return time.Time{}, time.Time{}, errors.New("periode jadwal tidak valid")
	}
	if periodDuration <= 0 {
		return time.Time{}, time.Time{}, errors.New("durasi periode jadwal tidak valid")
	}
	if periodsPerDay > 0 && period > periodsPerDay {
		return time.Time{}, time.Time{}, errors.New("periode melebihi batas maksimum jam pelajaran per hari")
	}

	startTime, err := time.ParseInLocation("15:04", startTimeStr, loc)
	if err != nil {
		return time.Time{}, time.Time{}, fmt.Errorf("format start_time (%s) tidak valid: %w", startTimeStr, err)
	}

	startBase := time.Date(now.Year(), now.Month(), now.Day(), startTime.Hour(), startTime.Minute(), 0, 0, loc)
	startPeriod := startBase.Add(time.Duration(period-1) * time.Duration(periodDuration) * time.Minute)
	endPeriod := startPeriod.Add(time.Duration(periodDuration) * time.Minute)
	return startPeriod, endPeriod, nil
}

// CalculateScheduleSlotStatus menentukan status sesi jadwal (akan datang / berlangsung / selesai).
func CalculateScheduleSlotStatus(
	scheduleDay, todayStr string,
	now, startPeriod, endPeriod time.Time,
	statusUpcoming, statusRunning, statusFinished string,
) string {
	if scheduleDay != todayStr {
		return statusUpcoming
	}
	switch {
	case now.Before(startPeriod):
		return statusUpcoming
	case !now.Before(endPeriod):
		return statusFinished
	default:
		return statusRunning
	}
}
