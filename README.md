# Qorvyx

![Qorvyx wordmark and symbol on a black background](docs/assets/qorvyx-banner.png)

A standalone controller that calculates concurrency limits for application task groups.

[![CI status](https://github.com/tavinhoo/qorvyx/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/tavinhoo/qorvyx/actions/workflows/ci.yml?query=branch%3Amain) [![Go 1.24.0](https://img.shields.io/badge/Go-1.24.0-404040)](go.mod)

## Quickstart

From the repository root, run the demo with Go 1.24.0.

```sh
go run ./cmd/controller
```

The demo prints one decision and exits.

```text
application=orders instance=worker-1 group=fulfillment observation=obs-1 limit=8 reason=fixed_baseline
```

**Status.** This bootstrap runs an in-memory demo using a fixed policy, while an adaptive policy and a transport for application adapters are planned for later stages.

## Local development

The project uses the standard library. CI uses the Go version in `go.mod`. Make is optional and its recipes use a POSIX shell.

| Make | Without Make |
| --- | --- |
| `make run` | `go run ./cmd/controller` |
| `make build` | `go build ./...` |
| `make fmt` | `go fmt ./...` |
| `make test` | `go test ./...` |
| `make check` | Run `gofmt -l .` and confirm it prints no paths, then run `go vet ./...` and `go test ./...`. |

CI runs the build and checks on Ubuntu and adds `go test -race ./...`, which can also run locally with cgo and a compatible toolchain.

## Go library

Import `github.com/tavinhoo/qorvyx` to get a recommendation directly from Go.

```go
package main

import (
	"fmt"
	"log"

	"github.com/tavinhoo/qorvyx"
)

func main() {
	baseline := qorvyx.FixedBaseline{Limit: 4}
	decision, err := baseline.Decide(qorvyx.Observation{
		ApplicationID:  "demo-worker",
		InstanceID:     "local-1",
		TaskGroupID:    "batch",
		ObservationID:  "obs-1",
		EffectiveLimit: 2,
		RunningTasks:   2,
		QueuedTasks:    4,
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("limit=%d reason=%s\n", decision.Limit, decision.Reason)
}
```

The example prints `limit=4 reason=fixed_baseline`. The worker adapter supplies the observation from its executor snapshot and applies the returned limit.

Run the library example from this repository with `go test -run '^ExampleFixedBaseline$' -v .`.

## Architecture

The adapter observes a task group and applies the returned limit to its executor. The transport delivers observations and decisions. The controller computes the limit in `internal/control`. Future state can be scoped by application, instance, and task group.

The demo creates an observation with the current concurrency cap and counts of running and waiting tasks. The baseline validates the observation and returns its configured cap with the full observation reference.

```mermaid
sequenceDiagram
    participant Demo as Demo (cmd/controller)
    participant Policy as FixedBaseline (internal/control)
    Demo->>Policy: Decide with effective limit 4, running 3, queued 5
    Policy->>Policy: Validate and return configured limit
    Policy-->>Demo: Limit 8, reason fixed_baseline
```

HTTP, messaging, databases, Docker, dashboards, and SDKs are outside this bootstrap.

## Codex

Trust the repository in Codex to load its shared `.codex/config.toml`.
