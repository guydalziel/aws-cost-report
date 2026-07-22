package main

import (
	"fmt"
	"time"
)

// ReportPeriod is the resolved date range for a cost report, plus how to
// present it.
type ReportPeriod struct {
	Start        time.Time // inclusive
	End          time.Time // exclusive, per the Cost Explorer API's TimePeriod.End semantics
	Header       string
	ShowEstimate bool
}

const monthLayout = "2006-01"
const dayLayout = "2006-01-02"

// ResolvePeriod validates the --month/--start/--end flag combination and
// resolves it to a concrete ReportPeriod. now is passed in explicitly
// (rather than read from time.Now() here) so this function is testable
// without depending on the wall clock.
func ResolvePeriod(month, start, end string, now time.Time) (ReportPeriod, error) {
	if month != "" && (start != "" || end != "") {
		return ReportPeriod{}, fmt.Errorf("--month cannot be combined with --start/--end")
	}
	if (start == "") != (end == "") {
		return ReportPeriod{}, fmt.Errorf("--start and --end must be given together")
	}

	if start != "" {
		return resolveRange(start, end)
	}
	if month != "" {
		return resolveMonth(month, now)
	}
	return resolveMonth(now.Format(monthLayout), now)
}

func resolveMonth(month string, now time.Time) (ReportPeriod, error) {
	parsed, err := time.Parse(monthLayout, month)
	if err != nil {
		return ReportPeriod{}, fmt.Errorf("--month must be in YYYY-MM format, got %q", month)
	}

	start := time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)

	nowMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	showEstimate := start.Equal(nowMonth)

	return ReportPeriod{
		Start:        start,
		End:          end,
		Header:       fmt.Sprintf("AWS Monthly Cost and Usage Report - %s %d", start.Month(), start.Year()),
		ShowEstimate: showEstimate,
	}, nil
}

func resolveRange(start, end string) (ReportPeriod, error) {
	startDate, err := time.Parse(dayLayout, start)
	if err != nil {
		return ReportPeriod{}, fmt.Errorf("--start must be in YYYY-MM-DD format, got %q", start)
	}
	endDate, err := time.Parse(dayLayout, end)
	if err != nil {
		return ReportPeriod{}, fmt.Errorf("--end must be in YYYY-MM-DD format, got %q", end)
	}
	if endDate.Before(startDate) {
		return ReportPeriod{}, fmt.Errorf("--end (%s) is before --start (%s)", end, start)
	}

	return ReportPeriod{
		Start:        startDate,
		End:          endDate.AddDate(0, 0, 1), // API End is exclusive; --end is inclusive
		Header:       fmt.Sprintf("AWS Cost and Usage Report - %s to %s", start, end),
		ShowEstimate: false,
	}, nil
}

// daysInMonth returns how many days are in the given month.
func daysInMonth(year int, month time.Month) int {
	firstOfNextMonth := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
	return firstOfNextMonth.AddDate(0, 0, -1).Day()
}
