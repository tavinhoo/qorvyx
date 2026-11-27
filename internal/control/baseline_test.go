package control_test

import (
	"testing"

	"github.com/tavinhoo/qorvyx/internal/control"
)

func TestFixedBaselineDecide(t *testing.T) {
	baseline := control.FixedBaseline{Limit: 8}
	observation := exampleObservation()
	want := control.Decision{
		Observation: observation.Ref,
		Limit:       8,
		Reason:      "fixed_baseline",
	}

	decision, err := baseline.Decide(observation)
	if err != nil || decision != want {
		t.Fatalf("Decide() = %+v, %v; want %+v, nil", decision, err, want)
	}

	// A limit decrease can leave more tasks running than the executor allows to start.
	observation.Ref.ObservationID = "obs-2"
	observation.EffectiveLimit = 2
	observation.RunningTasks = 6
	observation.QueuedTasks = 0
	want.Observation = observation.Ref

	decision, err = baseline.Decide(observation)
	if err != nil || decision != want {
		t.Fatalf("Decide() after a load change = %+v, %v; want %+v, nil", decision, err, want)
	}
}

func TestFixedBaselineRejectsInvalidLimit(t *testing.T) {
	for _, limit := range []int{0, -1} {
		baseline := control.FixedBaseline{Limit: limit}
		decision, err := baseline.Decide(exampleObservation())
		if err == nil || err.Error() != "fixed baseline limit must be positive" || decision != (control.Decision{}) {
			t.Errorf("Decide() with baseline limit %d = %+v, %v; want zero decision and a limit error", limit, decision, err)
		}
	}
}

func TestFixedBaselineRejectsInvalidObservation(t *testing.T) {
	tests := []struct {
		name   string
		change func(*control.Observation)
		want   string
	}{
		{"blank application ID", func(o *control.Observation) { o.Ref.ApplicationID = " " }, "application ID is required"},
		{"missing instance ID", func(o *control.Observation) { o.Ref.InstanceID = "" }, "instance ID is required"},
		{"missing task group ID", func(o *control.Observation) { o.Ref.TaskGroupID = "" }, "task group ID is required"},
		{"missing observation ID", func(o *control.Observation) { o.Ref.ObservationID = "" }, "observation ID is required"},
		{"zero effective limit", func(o *control.Observation) { o.EffectiveLimit = 0 }, "effective limit must be positive"},
		{"negative effective limit", func(o *control.Observation) { o.EffectiveLimit = -1 }, "effective limit must be positive"},
		{"negative running tasks", func(o *control.Observation) { o.RunningTasks = -1 }, "running tasks must be non-negative"},
		{"negative queued tasks", func(o *control.Observation) { o.QueuedTasks = -1 }, "queued tasks must be non-negative"},
	}
	baseline := control.FixedBaseline{Limit: 8}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			observation := exampleObservation()
			tt.change(&observation)

			decision, err := baseline.Decide(observation)
			if err == nil || err.Error() != tt.want || decision != (control.Decision{}) {
				t.Errorf("Decide() = %+v, %v; want zero decision and %q", decision, err, tt.want)
			}
		})
	}
}

func exampleObservation() control.Observation {
	return control.Observation{
		Ref: control.ObservationRef{
			ApplicationID: "orders",
			InstanceID:    "worker-1",
			TaskGroupID:   "fulfillment",
			ObservationID: "obs-1",
		},
		EffectiveLimit: 4,
		RunningTasks:   3,
		QueuedTasks:    5,
	}
}
