# Date Range / Month Report Flags Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let `usagecost` report on a specific past month (`--month YYYY-MM`) or an arbitrary date range (`--start`/`--end YYYY-MM-DD`), instead of only ever reporting the current month to date.

**Architecture:** A new pure-logic file (`period.go`) validates the `--month`/`--start`/`--end` flags and resolves them into a `ReportPeriod` (API date range, report header text, whether to show the extrapolated estimate line). `main.go` is rewritten to call it, and its result-processing loop is changed from printing one table per `ResultsByTime` entry to accumulating a `map[string]float64` of cost per service across all entries — this both implements "combine multi-month ranges into one report" and fixes an existing bug where the running total was never reset between entries.

**Tech Stack:** Go 1.16, `github.com/aws/aws-sdk-go-v2` (costexplorer), `github.com/droundy/goopt`, stdlib only for the new code.

## Global Constraints

- Go module stays on `go 1.16` (per `go.mod`) — no language features newer than that.
- No new dependencies. `sort`, `strconv`, `time`, `fmt`, `os` (all stdlib) are the only imports the new/changed code needs.
- `--month` format: `YYYY-MM`. `--start`/`--end` format: `YYYY-MM-DD`.
- `--end` is inclusive from the user's perspective; the Cost Explorer API's `TimePeriod.End` is exclusive, so it must be adjusted by +1 day internally.
- No mocking of the AWS SDK in tests — `GetCostAndUsage` itself is verified manually against real AWS, not with automated tests.
- Every commit message ends with `Co-Authored-By: Claude Sonnet 5 <noreply@anthropic.com>` (per this repo's established convention from the baseline/spec commits).

---

### Task 1: Period resolution (`period.go`)

**Files:**
- Create: `period.go`
- Test: `period_test.go`

**Interfaces:**
- Consumes: nothing (stdlib `time`/`fmt` only).
- Produces (consumed by Task 2):
  - `type ReportPeriod struct { Start, End time.Time; Header string; ShowEstimate bool }`
  - `func ResolvePeriod(month, start, end string, now time.Time) (ReportPeriod, error)`
  - `func daysInMonth(year int, month time.Month) int`
  - `const dayLayout = "2006-01-02"`

- [ ] **Step 1: Write the failing tests**

Create `period_test.go`:

```go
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
```

- [ ] **Step 2: Run the tests and verify they fail**

Run: `go test ./... 2>&1`
Expected: compile failure — `undefined: ResolvePeriod` (and `undefined: daysInMonth`), since `period.go` doesn't exist yet.

- [ ] **Step 3: Write the implementation**

Create `period.go`:

```go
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
```

- [ ] **Step 4: Run the tests and verify they pass**

Run: `go test ./... -v 2>&1`
Expected: all `TestResolvePeriod_*` and `TestDaysInMonth` cases `PASS`, `ok` summary line, exit code 0.

- [ ] **Step 5: Commit**

```bash
cd /home/gdalziel/src/go/usagecost
git add period.go period_test.go
git commit -m "$(cat <<'EOF'
Add period resolution for --month/--start/--end flags

Co-Authored-By: Claude Sonnet 5 <noreply@anthropic.com>
EOF
)"
```

---

### Task 2: Wire flags into `main.go` and fix the multi-period total bug

**Files:**
- Modify: `main.go` (full rewrite — removes `CostReportDate`/`Date`, adds new flags, uses `ResolvePeriod`, rewrites the result-processing loop)

**Interfaces:**
- Consumes: `ReportPeriod`, `ResolvePeriod`, `daysInMonth`, `dayLayout` from Task 1 (`period.go`, same package, no import needed).
- Produces: n/a — this is the program's entry point; nothing else in the codebase depends on it.

- [ ] **Step 1: Replace `main.go`**

Replace the full contents of `main.go` with:

```go
package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
	"github.com/droundy/goopt"
)

var selectedProfile = goopt.String([]string{"-p", "--profile"}, "", "Set the AWS profile to use")
var selectedMonth = goopt.String([]string{"-m", "--month"}, "", "Report on a specific month (YYYY-MM)")
var selectedStart = goopt.String([]string{"--start"}, "", "Start date for a custom range (YYYY-MM-DD, inclusive)")
var selectedEnd = goopt.String([]string{"--end"}, "", "End date for a custom range (YYYY-MM-DD, inclusive)")

// ------------------------------

func exit_program(msg string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, msg+"\n", args...)
	os.Exit(1)
}

// ------------------------------

func main() {
	var AWSRegion string = "us-east-1"
	var costReport costexplorer.GetCostAndUsageInput
	var AWSProfile string = "default"

	goopt.Summary = "Get AWS Usage costs"
	goopt.Parse(nil)

	if *selectedProfile != "" {
		AWSProfile = *selectedProfile
	}

	now := time.Now()
	period, err := ResolvePeriod(*selectedMonth, *selectedStart, *selectedEnd, now)
	if err != nil {
		exit_program("%v", err)
	}

	// Configure cost report
	costReport.Metrics = []string{"BlendedCost"}
	costReport.Granularity = "MONTHLY"
	costReport.GroupBy = []types.GroupDefinition{
		types.GroupDefinition{
			Type: "DIMENSION",
			Key:  aws.String("SERVICE"),
		},
	}
	costReport.TimePeriod = &types.DateInterval{
		Start: aws.String(period.Start.Format(dayLayout)),
		End:   aws.String(period.End.Format(dayLayout)),
	}

	// Populate AWS config with external config values
	AWSConfig, err := config.LoadDefaultConfig(context.TODO(),
		config.WithSharedConfigProfile(AWSProfile),
	)
	if err != nil {
		panic("configuration error, " + err.Error())
	}

	// Create a new client with provided config
	ce := costexplorer.NewFromConfig(AWSConfig, func(o *costexplorer.Options) {
		o.Region = AWSRegion
	})

	// Request the cost report
	CostAndUsageData, err := ce.GetCostAndUsage(context.TODO(), &costReport)
	if err != nil {
		exit_program("Unable to create cost report, %v", err)
	}

	fmt.Printf("\n%s\n\n", period.Header)

	// Sum each service's cost across every returned time period, so a
	// multi-month --start/--end range collapses into one combined report
	// instead of printing a separate, incorrectly-accumulated total per
	// period.
	serviceTotals := map[string]float64{}
	for _, result := range CostAndUsageData.ResultsByTime {
		for _, group := range result.Groups {
			service := group.Keys[0]
			for _, metric := range group.Metrics {
				amount, _ := strconv.ParseFloat(*metric.Amount, 64)
				serviceTotals[service] += amount
			}
		}
	}

	services := make([]string, 0, len(serviceTotals))
	for service := range serviceTotals {
		services = append(services, service)
	}
	sort.Strings(services)

	var costReportTotal float64
	for _, service := range services {
		amount := serviceTotals[service]
		fmt.Printf("%10.2f  %s\n", amount, service)
		costReportTotal += amount
	}
	fmt.Println("  ----------------------")
	fmt.Printf("%10.2f  Total\n\n", costReportTotal)

	if period.ShowEstimate {
		daysElapsed := now.Day()
		totalDays := daysInMonth(now.Year(), now.Month())
		fmt.Printf("%10.2f  Estimated Monthly Cost\n", (costReportTotal/float64(daysElapsed))*float64(totalDays))
	}
}
```

- [ ] **Step 2: Build and vet**

Run: `cd /home/gdalziel/src/go/usagecost && go build -o usagecost . && go vet ./...`
Expected: both commands exit 0 with no output (build produces the `usagecost` binary, `vet` reports nothing).

- [ ] **Step 3: Smoke-test the validation paths (no AWS credentials needed)**

These all fail inside `ResolvePeriod`, before any AWS config/client code runs, so they work offline:

```bash
./usagecost --month 2026-07 --start 2026-07-01 --end 2026-07-10; echo "exit: $?"
./usagecost --start 2026-07-01; echo "exit: $?"
./usagecost --month 2026/07; echo "exit: $?"
./usagecost --start 2026-07-10 --end 2026-07-01; echo "exit: $?"
```

Expected, in order:
- `--month cannot be combined with --start/--end` on stderr, `exit: 1`
- `--start and --end must be given together` on stderr, `exit: 1`
- a message containing `--month must be in YYYY-MM format` on stderr, `exit: 1`
- a message containing `is before --start` on stderr, `exit: 1`

- [ ] **Step 4: Commit**

```bash
cd /home/gdalziel/src/go/usagecost
git add main.go
git commit -m "$(cat <<'EOF'
Support --month and --start/--end report periods

Combines results from multiple Cost Explorer time periods into one
report instead of printing a running (and therefore wrong) total per
period, which also fixes that latent bug for the existing single-month
case going forward.

Co-Authored-By: Claude Sonnet 5 <noreply@anthropic.com>
EOF
)"
```

---

### Task 3: Manual verification against real AWS

**Files:** none — verification only, no code changes, no commit at the end.

**Interfaces:**
- Consumes: the `usagecost` binary built in Task 2.
- Produces: n/a.

- [ ] **Step 1: Default behavior is unchanged**

Run: `./usagecost`
Expected: header `AWS Monthly Cost and Usage Report - July 2026`, a service cost table, a `Total` line, and an `Estimated Monthly Cost` line at the end. Dollar amounts will vary — just confirm no error and the estimate line is present.

- [ ] **Step 2: `--month` for the current month matches the default**

Run: `./usagecost --month 2026-07`
Expected: same shape as Step 1 (estimate line present), since July 2026 is the current month.

- [ ] **Step 3: `--month` for a past month**

Run: `./usagecost --month 2026-05`
Expected: header `AWS Monthly Cost and Usage Report - May 2026`, service table, `Total` line, and **no** `Estimated Monthly Cost` line.

- [ ] **Step 4: `--start`/`--end` single-day range**

Run: `./usagecost --start 2026-07-01 --end 2026-07-01`
Expected: header `AWS Cost and Usage Report - 2026-07-01 to 2026-07-01`, service table, `Total` line, no estimate line.

- [ ] **Step 5: `--start`/`--end` multi-month range**

Run: `./usagecost --start 2026-05-01 --end 2026-06-30`
Expected: header `AWS Cost and Usage Report - 2026-05-01 to 2026-06-30`, **one** combined service table (each service appears once, not once per month), a single `Total` line summing May+June, no estimate line. This is the scenario that exercises the multi-`ResultsByTime`-entry combining logic from Task 2 — confirm there are no duplicate service rows and the total looks like a plausible sum of two months rather than an inflated running total.

- [ ] **Step 6: Report results**

Note any discrepancy from the expectations above. If everything matches, the feature is done — no further commits needed since Task 2 already committed the working code.
