# Building memctl

memctl is a Go module (`bitbucket.org/pryoninc/memctl`). This document covers local builds, tests, and install paths.

## Requirements

- **Go:** version **1.25** or newer (see `go.mod` in the repository root).
- **Git:** optional but recommended so `Makefile` can embed version metadata from tags and commits.
- **gofmt:** required for the `lint` target (see below).

## Get the code

Clone the repository and `cd` to the module root (the directory containing `go.mod` and `Makefile`).

## Makefile targets

From the module root:

| Target | Command | Purpose |
|--------|---------|---------|
| Build | `make build` | Produces `bin/memctl` with version/commit/date injected |
| Test | `make test` | Runs `go test ./...` |
| Lint | `make lint` | Runs `go vet` and checks `gofmt` (excludes `.beads/`) |
| Install | `make install` | `go install` with the same linker flags as `build` |
| Clean | `make clean` | Removes `bin/` |

Example:

```bash
make build
./bin/memctl version
```

### Version metadata

`Makefile` sets:

```makefile
LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildDate=$(DATE)"
```

- `VERSION` — `git describe --tags --always --dirty`, or `dev` if git metadata is unavailable
- `COMMIT` — short SHA, or `none`
- `DATE` — UTC build timestamp

Override when invoking make:

```bash
VERSION=1.2.3 COMMIT=abc1234 make build
```

## Without Make

```bash
go build -o memctl ./cmd/memctl
./memctl version
```

To match Makefile injection manually:

```bash
go build \
  -ldflags "-X main.version=dev -X main.commit=$(git rev-parse --short HEAD) -X main.buildDate=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o memctl \
  ./cmd/memctl
```

## Install into GOPATH / bin

```bash
make install
# or
go install -ldflags "..." ./cmd/memctl
```

Ensure `$GOPATH/bin` or `$(go env GOPATH)/bin` is on your `PATH`.

## Tests and CI

- **Tests:** `go test ./...` or `make test`
- **Lint:** `make lint` — keep Go sources gofmt-formatted; fix with `gofmt -w` on reported files

## Cross-compilation

The stock `Makefile` only builds for the current `GOOS`/`GOARCH`. For other platforms, set environment variables:

```bash
GOOS=linux GOARCH=amd64 make build
```

Adjust output path if you do not want different builds to overwrite `bin/memctl`.

---

## Related documentation

- [usage.md](usage.md) — running memctl after you build it
- [design.md](design.md) — build system notes and dependency versions in context
