package main

import (
	"testing"
	"time"
)

func TestResolvePeriod_Default(t *testing.T) {
	now := time.Date(2026, time.July, 22, 10, 0, 0, 0, time.UTC)

	period, err := ResolvePeriod("", "", "", now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantStart := time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, time.August, 1, 0, 0, 0, 0, time.UTC)
	if !period.Start.Equal(wantStart) {
		t.Errorf("Start = %v, want %v", period.Start, wantStart)
	}
	if !period.End.Equal(wantEnd) {
		t.Errorf("End = %v, want %v", period.End, wantEnd)
	}
	if period.Header != "AWS Monthly Cost and Usage Report - July 2026" {
		t.Errorf("Header = %q, want %q", period.Header, "AWS Monthly Cost and Usage Report - July 2026")
	}
	if !period.ShowEstimate {
		t.Error("ShowEstimate = false, want true for the current month")
	}
}

func TestResolvePeriod_MonthCurrent(t *testing.T) {
	now := time.Date(2026, time.July, 22, 10, 0, 0, 0, time.UTC)

	period, err := ResolvePeriod("2026-07", "", "", now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !period.ShowEstimate {
		t.Error("ShowEstimate = false, want true when --month equals the current month")
	}
}

func TestResolvePeriod_MonthPast(t *testing.T) {
	now := time.Date(2026, time.July, 22, 10, 0, 0, 0, time.UTC)

	period, err := ResolvePeriod("2026-05", "", "", now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantStart := time.Date(2026, time.May, 1, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, time.June, 1, 0, 0, 0, 0, time.UTC)
	if !period.Start.Equal(wantStart) {
		t.Errorf("Start = %v, want %v", period.Start, wantStart)
	}
	if !period.End.Equal(wantEnd) {
		t.Errorf("End = %v, want %v", period.End, wantEnd)
	}
	if period.Header != "AWS Monthly Cost and Usage Report - May 2026" {
		t.Errorf("Header = %q, want %q", period.Header, "AWS Monthly Cost and Usage Report - May 2026")
	}
	if period.ShowEstimate {
		t.Error("ShowEstimate = true, want false for a past month")
	}
}

func TestResolvePeriod_MonthInvalidFormat(t *testing.T) {
	now := time.Date(2026, time.July, 22, 10, 0, 0, 0, time.UTC)

	if _, err := ResolvePeriod("2026/07", "", "", now); err == nil {
		t.Fatal("expected an error for an invalid --month format, got nil")
	}
}

func TestResolvePeriod_MonthWithRangeConflict(t *testing.T) {
	now := time.Date(2026, time.July, 22, 10, 0, 0, 0, time.UTC)

	if _, err := ResolvePeriod("2026-07", "2026-07-01", "", now); err == nil {
		t.Fatal("expected an error when --month is combined with --start, got nil")
	}
}

func TestResolvePeriod_StartWithoutEnd(t *testing.T) {
	now := time.Date(2026, time.July, 22, 10, 0, 0, 0, time.UTC)

	if _, err := ResolvePeriod("", "2026-07-01", "", now); err == nil {
		t.Fatal("expected an error for --start without --end, got nil")
	}
}

func TestResolvePeriod_EndWithoutStart(t *testing.T) {
	now := time.Date(2026, time.July, 22, 10, 0, 0, 0, time.UTC)

	if _, err := ResolvePeriod("", "", "2026-07-01", now); err == nil {
		t.Fatal("expected an error for --end without --start, got nil")
	}
}

func TestResolvePeriod_RangeSingleDay(t *testing.T) {
	now := time.Date(2026, time.July, 22, 10, 0, 0, 0, time.UTC)

	period, err := ResolvePeriod("", "2026-07-01", "2026-07-01", now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantStart := time.Date(2026, time.July, 1, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, time.July, 2, 0, 0, 0, 0, time.UTC)
	if !period.Start.Equal(wantStart) {
		t.Errorf("Start = %v, want %v", period.Start, wantStart)
	}
	if !period.End.Equal(wantEnd) {
		t.Errorf("End = %v, want %v", period.End, wantEnd)
	}
	if period.Header != "AWS Cost and Usage Report - 2026-07-01 to 2026-07-01" {
		t.Errorf("Header = %q, want %q", period.Header, "AWS Cost and Usage Report - 2026-07-01 to 2026-07-01")
	}
	if period.ShowEstimate {
		t.Error("ShowEstimate = true, want false for a custom range")
	}
}

func TestResolvePeriod_RangeMultiMonth(t *testing.T) {
	now := time.Date(2026, time.July, 22, 10, 0, 0, 0, time.UTC)

	period, err := ResolvePeriod("", "2026-05-15", "2026-06-10", now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantStart := time.Date(2026, time.May, 15, 0, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, time.June, 11, 0, 0, 0, 0, time.UTC)
	if !period.Start.Equal(wantStart) {
		t.Errorf("Start = %v, want %v", period.Start, wantStart)
	}
	if !period.End.Equal(wantEnd) {
		t.Errorf("End = %v, want %v", period.End, wantEnd)
	}
}

func TestResolvePeriod_RangeEndBeforeStart(t *testing.T) {
	now := time.Date(2026, time.July, 22, 10, 0, 0, 0, time.UTC)

	if _, err := ResolvePeriod("", "2026-07-10", "2026-07-01", now); err == nil {
		t.Fatal("expected an error when --end is before --start, got nil")
	}
}

func TestResolvePeriod_RangeInvalidFormat(t *testing.T) {
	now := time.Date(2026, time.July, 22, 10, 0, 0, 0, time.UTC)

	if _, err := ResolvePeriod("", "07-01-2026", "2026-07-10", now); err == nil {
		t.Fatal("expected an error for an invalid --start format, got nil")
	}
}

func TestDaysInMonth(t *testing.T) {
	cases := []struct {
		year  int
		month time.Month
		want  int
	}{
		{2026, time.April, 30},
		{2026, time.July, 31},
		{2024, time.February, 29}, // leap year
		{2026, time.February, 28},
		{2026, time.December, 31},
	}

	for _, c := range cases {
		got := daysInMonth(c.year, c.month)
		if got != c.want {
			t.Errorf("daysInMonth(%d, %s) = %d, want %d", c.year, c.month, got, c.want)
		}
	}
}
