package main

import (
	"fmt"
	"os"

	"github.com/tavinhoo/qorvyx/internal/control"
)

func main() {
	baseline := control.FixedBaseline{Limit: 8}
	observation := control.Observation{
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

	decision, err := baseline.Decide(observation)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ref := decision.Observation
	fmt.Printf("application=%s instance=%s group=%s observation=%s limit=%d reason=%s\n",
		ref.ApplicationID, ref.InstanceID, ref.TaskGroupID, ref.ObservationID, decision.Limit, decision.Reason)
}
