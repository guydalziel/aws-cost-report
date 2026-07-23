# CI lint/check integration — design

## Problem

`usagecost` has no automated check on commit — nothing runs `gofmt`, `go vet`,
`go build`, `go test`, or a linter against pushed code or merge requests.

## Goals

- A GitLab CI pipeline that runs on every merge request and every push to the
  default branch, and fails the pipeline on any lint/format/vet/build/test
  failure.
- Match the existing convention already established by the sibling project
  `dalziel-engineering/automation/tooling/aws/vpcinfo`, so the org's two Go
  CLI tools share one CI/lint convention rather than each inventing its own.

## Non-goals

- Deploy/release automation (this is check-only, no publishing step).
- Any check beyond what vpcinfo already established (no new linters beyond
  vpcinfo's set, no coverage thresholds, no additional stages).

## Code fixes (required for a clean first pipeline run)

Verified locally: running `golangci-lint` (vpcinfo's exact config, see below)
against the current code surfaces 3 pre-existing `revive` findings, all in
`main.go`. Fixed as part of this work so the first pipeline run is green
rather than red on day one:

- `exit_program` → `exitProgram` (Go naming convention: no underscores in
  identifiers), including its one call site.
- `var AWSRegion string = "us-east-1"` → `var AWSRegion = "us-east-1"` (the
  type is inferred from the right-hand side; the explicit type is redundant).
- Same fix for `var AWSProfile string = "default"`.

No other linter in the enabled set (`gosec`, `errorlint`, `unconvert`,
`misspell`, `noctx`) reported anything against the current code — verified
locally.

## go.mod

Bump `go 1.16` → `go 1.25.0`, matching vpcinfo's declared version, then run
`go mod tidy`. Verified locally: `go mod tidy` only adds explicit
`// indirect` require entries (a mechanical side effect of Go's module graph
pruning rules changing at `go 1.17`) — no dependency version changes. `gofmt
-l .`, `go vet ./...`, `go build ./...`, and `go test ./...` all pass clean
against the bumped module.

## `.gitlab-ci.yml`

Mirrors `vpcinfo`'s `.gitlab-ci.yml` structure exactly, adapted only for this
repo's flat file layout (no `cmd/`/`internal/` subdirectories — vpcinfo's
`gofmt -l ./cmd ./internal` becomes `gofmt -l .` here):

```yaml
workflow:
  rules:
    - if: '$CI_PIPELINE_SOURCE == "merge_request_event"'
    - if: '$CI_COMMIT_BRANCH == $CI_DEFAULT_BRANCH'
    - when: never

stages:
  - validate

default:
  interruptible: true

variables:
  GOPATH: "$CI_PROJECT_DIR/.cache/go"
  GOMODCACHE: "$CI_PROJECT_DIR/.cache/go-mod"

go:
  stage: validate
  image: golang:1.25
  cache:
    key:
      files:
        - go.sum
    paths:
      - .cache/go/
      - .cache/go-mod/
  script:
    - gofmt -l . | tee /tmp/gofmt.out
    - test ! -s /tmp/gofmt.out
    - go vet ./...
    - go build ./...
    - go test ./...

lint:
  stage: validate
  image: golang:1.25
  cache:
    key:
      files:
        - go.sum
    paths:
      - .cache/go/
      - .cache/go-mod/
  script:
    # The golangci/golangci-lint Docker image bundles a binary built with
    # whatever Go was current at release time, which lags behind go.mod's
    # go directive and makes golangci-lint refuse to run. Building it here
    # with the same Go toolchain as the `go` job avoids that mismatch.
    - export PATH="$(go env GOPATH)/bin:$PATH"
    - go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8
    - golangci-lint run ./...
```

## `.golangci.yml`

Identical to vpcinfo's:

```yaml
run:
  timeout: 5m

linters:
  enable:
    - gosec
    - errorlint
    - unconvert
    - misspell
    - revive
    - noctx

issues:
  exclude-rules:
    # Test files construct fixtures with pointer-heavy AWS SDK types;
    # requiring every field to be validated adds noise, not safety.
    - path: _test\.go
      linters:
        - gosec
```

## Testing

Already verified locally, end to end, against a scratch copy of the repo:
`gofmt`, `go vet`, `go build`, `go test`, and `golangci-lint run` (vpcinfo's
exact config) all pass clean once the code fixes and go.mod bump above are
applied. No new automated tests are needed for this change — it adds CI
config and fixes lint findings, it doesn't add new behavior to test.

## Rollout

Commit and push together with the already-pending, unpushed local commit
(`4d9e5eb`, replacing internal planning docs with a user-facing README) —
both are ready to go to `origin/master`.
