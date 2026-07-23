# costreport

`costreport` is a command-line tool that reports AWS spend by service for a given period, using the AWS Cost
Explorer API. Run it with no flags and it reports the current month to date, including an estimated total for
the full month.

## Requirements

- Go 1.16 or later, to build from source.
- AWS credentials configured for the profile you pass (the `default` profile if you don't), with permission
  to call `ce:GetCostAndUsage`.

## Build

```sh
go build
```

This produces a `costreport` binary in the current directory.

## Usage

```sh
costreport [flags]
```

The following flags configure the report:

| Flag | Description |
|---|---|
| `-p`, `--profile` | AWS profile to use. Defaults to `default`. |
| `-m`, `--month` | Report on a specific month, in `YYYY-MM` format. |
| `--start` | Start date of a custom range, in `YYYY-MM-DD` format (inclusive). |
| `--end` | End date of a custom range, in `YYYY-MM-DD` format (inclusive). |

`--month` and `--start`/`--end` are mutually exclusive, and `--start`/`--end` must be given together. With no
period flag, the report covers the current month to date.

### Examples

Report on the current month:

```sh
costreport
```

Report on a specific past month:

```sh
costreport --month 2026-06
```

Report on a custom date range:

```sh
costreport --start 2026-06-01 --end 2026-06-15
```

Report using a named AWS profile:

```sh
costreport --profile production --month 2026-06
```

## Example output

The report prints a header naming the period, one line per AWS service sorted alphabetically, a total, and,
for the current month only, an estimated monthly cost extrapolated from the days elapsed so far. The figures
below are a mock example, not real billing data.

```
AWS Monthly Cost and Usage Report - July 2026

     64.30  AWS Key Management Service
      9.15  AWS Lambda
      2.61  Amazon CloudWatch
    412.18  Amazon Elastic Compute Cloud - Compute
    203.77  Amazon Relational Database Service
     18.42  Amazon Simple Storage Service
  ----------------------
    710.43  Total

    957.54  Estimated Monthly Cost
```
