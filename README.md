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

**Status.** The library offers FixedBaseline and Adaptive. The demo and HTTP server use FixedBaseline.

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

### Adaptive control

Run the [adaptive example](example_adaptive_test.go) with `go test -run '^ExampleAdaptive$' -v .`. A group starts with two busy slots and ten queued tasks. The first window completes ten tasks. The controller probes a third slot, then observes twelve completions in each of two equal windows. The 20% throughput gain exceeds the configured 5% threshold, and execution p95 stays at 60 ms against a 100 ms target. The controller keeps the third slot.

The example assumes immediate application. In an adapter, supply the actual limit in Observation.EffectiveLimit on the next call.

Create one controller with `NewAdaptive`. Calls for distinct application, instance and task group triples may run concurrently. Serialize observation, decision and application per triple. Send each observation once, in order. IDs identify snapshots and are not deduplicated. Each distinct triple retains state until the controller is discarded. Use stable group names and scope controllers to the lifetime of dynamic workloads.

Measure non-overlapping windows with a positive `Interval` (Go duration), a count of completions and their p95 duration. Use a consistent latency definition for `P95` and `Target`, including or excluding queue time in both. CPU is a fraction of capacity (1 means 100%, values above 1 are allowed). `Gain` and `Saturation` are fractions. Negative metrics, non-finite CPU, non-positive intervals and invalid observations return an error without changing history.

Report the actual `EffectiveLimit` for the entire window. Close the window before applying a change and start the next one after confirmation. Discard mixed measurements. If application is delayed, rejected or superseded, report the actual limit. A mismatch clears history and holds that limit for one observation. The controller cannot infer changes inside a window or detect omitted calls. For a measurement gap, submit a positive interval with missing metrics. Nil CPU, zero p95 or fewer than `Samples` completions hold the effective limit, break pressure streaks and cancel pending comparisons with cooldown. An incomplete probe leaves the observed limit in place.

With queued work, exactly full occupancy, CPU below saturation and p95 at or below target, probe one extra slot within bounds. The triggering window alone provides the reference rate. Compare total completions divided by total elapsed time over the next `Windows` measurements against that rate plus the required gain. This weights each second equally. Roll back if any p95 exceeds target, if every snapshot shows spare slots and an empty queue, or if gain is insufficient. Saturation in the final window distinguishes a saturated no-gain rollback. A change in task mix can also change throughput.

Outside a probe, `Windows` consecutive measurements with both CPU at or above saturation and p95 above target remove one slot down to `Min`. Skip `Cooldown` complete windows after evaluation or reduction. After rollback, defer new probes for at least `Windows` complete windows including cooldown. Pressure can still trigger a reduction after cooldown.

For example, with bounds 1–8, three minimum completions, two evaluation windows, one cooldown window, a 100 ms target, 5% gain and 90% saturation, 180 ms windows give 360 ms of evaluation and 180 ms of cooldown. A failed probe defers another attempt for at least 360 ms.

## HTTP quickstart

Start the server from the repository root. It binds to `127.0.0.1:8080` and returns a fixed limit of `4` by default. Use `-addr` and `-limit` to override those defaults.

```sh
go run ./cmd/qorvyx-server -addr 127.0.0.1:8080 -limit 4
```

In another terminal, run this example in Git Bash.

```bash
curl --include http://127.0.0.1:8080/v1/observations \
  --header 'Content-Type: application/json' \
  --data-binary @- <<'JSON'
{
  "application_id": "demo-worker",
  "instance_id": "local-1",
  "task_group_id": "batch",
  "observation_id": "obs-1",
  "effective_limit": 2,
  "running_tasks": 2,
  "queued_tasks": 4
}
JSON
```

`POST /v1/observations` returns HTTP 200 with an `application/json` body.

```json
{
  "application_id": "demo-worker",
  "instance_id": "local-1",
  "task_group_id": "batch",
  "observation_id": "obs-1",
  "limit": 4,
  "reason": "fixed_baseline"
}
```

The four IDs are required and are echoed in the decision. The effective limit must be a positive integer, and both task counts must be non-negative integers. A running count above the effective limit is valid after a limit reduction. The endpoint returns 400 for malformed JSON or invalid observations, 413 for bodies larger than 4 KiB, and 415 for requests without an `application/json` content type.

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

## Architecture

The adapter observes a task group and applies the returned limit to its executor. The HTTP handler in `internal/transport/httpapi` translates the JSON request into a core observation and translates the decision back into JSON. The controller computes the limit in `internal/control`. Future state can be scoped by application, instance, and task group.

The demo creates an observation with the current concurrency cap and counts of running and waiting tasks. The baseline validates the observation and returns its configured cap with the full observation reference.

```mermaid
sequenceDiagram
    participant Demo as Demo (cmd/controller)
    participant Policy as FixedBaseline (internal/control)
    Demo->>Policy: Decide with effective limit 4, running 3, queued 5
    Policy->>Policy: Validate and return configured limit
    Policy-->>Demo: Limit 8, reason fixed_baseline
```

Messaging, databases, Docker, dashboards, and SDKs are outside the current scope.

## Codex

Trust the repository in Codex to load its shared `.codex/config.toml`.
