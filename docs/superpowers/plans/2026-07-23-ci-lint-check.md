# CI Lint/Check Integration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a GitLab CI pipeline to `usagecost` that runs `gofmt`/`go vet`/`go build`/`go test`/`golangci-lint` on every merge request and every push to the default branch, mirroring the convention already established by the sibling project `dalziel-engineering/automation/tooling/aws/vpcinfo`.

**Architecture:** Two new config files (`.gitlab-ci.yml`, `.golangci.yml`) copied from vpcinfo's convention, adapted only for this repo's flat file layout. Three small mechanical fixes to `main.go` and a `go.mod` version bump are required first so the very first pipeline run is green rather than red — all verified locally in advance.

**Tech Stack:** GitLab CI, `golang:1.25` Docker image, `golangci-lint` v1.64.8.

## Global Constraints

- CI structure, image, cache paths, and golangci-lint version must match vpcinfo's convention exactly: `image: golang:1.25`, cache paths `.cache/go/` and `.cache/go-mod/` keyed on `go.sum`, `golangci-lint@v1.64.8` installed from source in the `lint` job (not the Docker image's bundled binary).
- Linter set is exactly `gosec`, `errorlint`, `unconvert`, `misspell`, `revive`, `noctx`, with `gosec` excluded on `_test.go` files — copied verbatim from vpcinfo's `.golangci.yml`.
- `go.mod`'s `go` directive becomes `1.25.0` (matching vpcinfo), via `go mod tidy` after editing the directive — not via manually editing dependency versions.
- No new automated tests are needed for this change (per the spec's Testing section) — this adds CI config and fixes lint findings, it doesn't add new behavior.
- Every commit message ends with the line `Co-Authored-By: Claude Sonnet 5 <noreply@anthropic.com>`.

---

### Task 1: Fix lint findings, bump go.mod, add CI config

**Files:**
- Modify: `main.go`
- Modify: `go.mod`, `go.sum`
- Create: `.gitlab-ci.yml`
- Create: `.golangci.yml`

**Interfaces:** N/A — no new functions, types, or cross-file interfaces. This is config plus three mechanical renames confined to `main.go`.

- [ ] **Step 1: Fix the 3 pre-existing lint findings in `main.go`**

Current `main.go` (96 lines). Make these exact changes:

Line 23, function definition:
```go
// before
func exit_program(msg string, args ...interface{}) {
// after
func exitProgram(msg string, args ...interface{}) {
```

Line 31:
```go
// before
	var AWSRegion string = "us-east-1"
// after
	var AWSRegion = "us-east-1"
```

Line 33:
```go
// before
	var AWSProfile string = "default"
// after
	var AWSProfile = "default"
```

Line 45, call site:
```go
// before
		exit_program("%v", err)
// after
		exitProgram("%v", err)
```

Line 78, call site:
```go
// before
		exit_program("Unable to create cost report, %v", err)
// after
		exitProgram("Unable to create cost report, %v", err)
```

No other lines change. `grep -n exit_program main.go` should return nothing after this step; `grep -n exitProgram main.go` should return 3 matches (the definition and 2 call sites).

- [ ] **Step 2: Verify no regressions from the rename**

Run: `go build -o usagecost . && go vet ./... && go test ./... -v 2>&1`
Expected: build and vet produce no output (exit 0), all 15 existing tests still `PASS` (this step doesn't touch `period.go` or `summarize.go`, so their tests are unaffected — this just confirms the rename didn't break `main.go`'s compile).

- [ ] **Step 3: Bump the go.mod version**

Edit `go.mod`, changing:
```go
// before
go 1.16
// after
go 1.25.0
```

Then run: `go mod tidy`

Expected: `go.sum` gains no new *direct* dependency version changes — `go mod tidy` on a `go 1.16` → `go 1.25.0` bump only adds explicit `// indirect` require entries to `go.mod` (a mechanical side effect of Go's module graph pruning rules that changed at `go 1.17`), it does not change any existing dependency's resolved version. After `go mod tidy`, `git diff go.mod` should show only the `go 1.16` → `go 1.25.0` line change plus a new `require (...)` block listing `// indirect` dependencies (`github.com/aws/aws-sdk-go-v2/credentials`, `.../feature/ec2/imds`, `.../internal/ini`, `.../service/internal/presigned-url`, `.../service/sso`, `.../service/sts`, `github.com/aws/smithy-go`) — no version number in the existing direct `require` block should change.

- [ ] **Step 4: Verify the version bump didn't break anything**

Run: `gofmt -l . && go vet ./... && go build -o usagecost . && go test ./... -v 2>&1`
Expected: `gofmt -l .` prints nothing (no formatting issues), `go vet`/`go build` produce no output, all 15 tests `PASS`.

- [ ] **Step 5: Create `.golangci.yml`**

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

- [ ] **Step 6: Create `.gitlab-ci.yml`**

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

- [ ] **Step 7: Verify golangci-lint passes locally with the final code**

Run: `golangci-lint run ./... 2>&1`

(If `golangci-lint` isn't installed locally: `go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8` first, matching the CI job's pinned version, then re-run.)

Expected: no output, exit 0 — zero findings, since the 3 findings from Step 1 are now fixed and no other linter in the enabled set reported anything against this codebase (already confirmed during design).

- [ ] **Step 8: Commit**

```bash
cd /home/gdalziel/src/go/usagecost
git add main.go go.mod go.sum .gitlab-ci.yml .golangci.yml
git commit -m "$(cat <<'EOF'
Add GitLab CI lint/check pipeline

Mirrors the CI convention already established by the sibling project
vpcinfo (same image, cache strategy, golangci-lint version, and linter
set), so both of the org's Go CLI tools share one CI/lint convention.
Fixes the 3 pre-existing revive findings (exit_program naming,
redundant var type declarations) and bumps go.mod to go 1.25.0 to
match vpcinfo and the CI image, so the pipeline is green from its
first run rather than failing immediately on pre-existing findings.

Co-Authored-By: Claude Sonnet 5 <noreply@anthropic.com>
EOF
)"
```
