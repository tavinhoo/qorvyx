# Qorvyx

Qorvyx is a standalone controller that calculates how many tasks an integrated application can run concurrently. This bootstrap uses a fixed baseline to demonstrate the observation-to-decision flow in memory.

## Run locally

Use Go 1.24.0, the version in `go.mod` and CI. The project uses the standard library. Make is optional and its recipes use a POSIX shell.

| Make | Without Make |
| --- | --- |
| `make run` | `go run ./cmd/controller` |
| `make build` | `go build ./...` |
| `make fmt` | `go fmt ./...` |
| `make test` | `go test ./...` |
| `make check` | Run `gofmt -l .` and confirm it prints no paths, then run `go vet ./...` and `go test ./...`. |

The demo prints one decision and exits:

```text
application=orders instance=worker-1 group=fulfillment observation=obs-1 limit=8 reason=fixed_baseline
```

CI runs the build and checks on Ubuntu and adds `go test -race ./...`, which can also run locally with cgo and a compatible toolchain.

## Architecture

The adapter observes a task group and applies the returned limit to its executor. The transport delivers observations and decisions. The controller computes the limit in `internal/control`. Future state can be scoped by application, instance, and task group.

The observation includes the current concurrency cap and counts of running and waiting tasks. The baseline validates those values and returns its configured cap with the full observation reference. The first transport and adaptive policy come in later stages. HTTP, messaging, databases, Docker, dashboards, and SDKs are outside this bootstrap.

## Codex

Trust the repository in Codex to load its shared `.codex/config.toml`.
