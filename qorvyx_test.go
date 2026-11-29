package qorvyx_test

import (
	"fmt"
	"testing"

	"github.com/tavinhoo/qorvyx"
)

func ExampleFixedBaseline() {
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
		panic(err)
	}

	fmt.Printf("limit=%d reason=%s\n", decision.Limit, decision.Reason)
	// Output: limit=4 reason=fixed_baseline
}

func TestFixedBaselineValidatesPublicInput(t *testing.T) {
	observation := qorvyx.Observation{
		ApplicationID:  "demo-worker",
		InstanceID:     "local-1",
		TaskGroupID:    "batch",
		ObservationID:  "obs-1",
		EffectiveLimit: 2,
	}

	var baseline qorvyx.FixedBaseline
	decision, err := baseline.Decide(observation)
	if err == nil || decision != (qorvyx.Decision{}) {
		t.Fatalf("Decide with an unconfigured baseline = %+v, %v; want zero decision and an error", decision, err)
	}

	baseline.Limit = 4
	observation.QueuedTasks = -1
	decision, err = baseline.Decide(observation)
	if err == nil || decision != (qorvyx.Decision{}) {
		t.Fatalf("Decide with a negative task count = %+v, %v; want zero decision and an error", decision, err)
	}
}
