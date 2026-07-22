# Date range / specific month flags — design

## Problem

`usagecost` only ever reports the current calendar month to date. There's no
way to check what a past month cost, or to total up an arbitrary date range.

## Goals

- `--month YYYY-MM` to report on a specific past or current calendar month.
- `--start YYYY-MM-DD` / `--end YYYY-MM-DD` to report on an arbitrary date
  range (both required together).
- No flags: unchanged default behavior (current month to date).

## Non-goals

- Per-month breakdown for multi-month `--start`/`--end` ranges (combined
  total only — see below).
- Mocking the AWS Cost Explorer API in tests.
- Any granularity other than `MONTHLY` (unchanged from today).

## CLI flags & validation

New flags alongside the existing `-p`/`--profile`:

- `-m`, `--month` — format `YYYY-MM`.
- `--start` — format `YYYY-MM-DD`.
- `--end` — format `YYYY-MM-DD`.

Validation, checked before any AWS call, all via the existing `exit_program`
helper:

- `--month` combined with `--start` or `--end` → error.
- `--start` given without `--end`, or vice versa → error.
- `--month` not matching `YYYY-MM`, or `--start`/`--end` not matching
  `YYYY-MM-DD` → error naming the expected format.
- `--end` earlier than `--start` → error. (`--end` equal to `--start` is
  valid — a single-day range, since `--end` is inclusive.)

## Period resolution

All three modes (default, `--month`, `--start`+`--end`) resolve to a single
internal `(reportStart, reportEnd time.Time)` pair before the existing
`GetCostAndUsageInput` construction, which is otherwise unchanged:

- **Default:** `reportStart` = 1st of current month, `reportEnd` = 1st of
  next month (today's existing behavior).
- **`--month YYYY-MM`:** `reportStart` = 1st of that month, `reportEnd` =
  1st of the following month.
- **`--start`/`--end`:** `reportStart` = `--start` as given. `--end` is
  **inclusive** from the user's perspective, but the Cost Explorer API's
  `TimePeriod.End` is exclusive, so `reportEnd` = `--end` + 1 day.

## Output changes

- **Header:**
  - Default / `--month`: unchanged format, `"AWS Monthly Cost and Usage
    Report - <Month> <Year>"`.
  - `--start`/`--end`: `"AWS Cost and Usage Report - <start> to <end>"`,
    using the user-supplied (inclusive) dates, not the internal
    exclusive-end date.
- **Combining multi-month results:** `GetCostAndUsage` with `MONTHLY`
  granularity returns one `ResultsByTime` entry per calendar month touched
  by the range. Rather than printing one table per entry, accumulate a
  `map[string]float64` of cost per service across *all* entries, then print
  a single combined table with one grand total. This is a one-month range in
  the default/`--month` cases, so the output there is unchanged; it only
  visibly changes behavior for multi-month `--start`/`--end` ranges.
- **Bug fix:** today, `costReportTotal` is declared once outside the loop
  over `ResultsByTime` and never reset per entry, so a query returning more
  than one entry would print each entry's "Total" line as a running
  cumulative sum rather than that entry's own total. This has never been
  visible before because every query so far has covered exactly one month.
  The per-service map accumulation above replaces this loop structure and
  fixes it as a side effect.
- **Estimated Monthly Cost line:** only printed when the effective query is
  exactly the current, in-progress calendar month — i.e. no flags given, or
  `--month` equal to the current month. Omitted for any past `--month` or
  any `--start`/`--end` range, since those periods are already complete (or,
  for a range, extrapolation doesn't have a well-defined meaning).

## Error handling

Covered under Validation above — all bad input is rejected before any AWS
call is made, with a message identifying which flag and what format was
expected.

## Testing

No test framework or tests exist in this repo today. Add `main_test.go`
covering the pure logic that doesn't require AWS credentials:

- Flag-combination validation (`--month` + `--start`/`--end` conflicts,
  lone `--start` or `--end`, bad date formats, `--end` earlier than
  `--start`, and `--end` equal to `--start` being accepted).
- Period resolution (default / `--month` / `--start`+`--end` → correct
  internal `reportStart`/`reportEnd`, including the exclusive-end-date
  adjustment).
- The "is this the current month" check that gates the Estimated Monthly
  Cost line.

The `GetCostAndUsage` call itself stays untested (mocking the AWS SDK is
disproportionate for this tool); verified manually against real AWS instead.
