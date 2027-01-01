package qorvyx_test

import (
	"fmt"
	"log"
	"time"

	"github.com/tavinhoo/qorvyx"
)

func ExampleAdaptive() {
	controller, err := qorvyx.NewAdaptive(qorvyx.AdaptiveConfig{
		Min: 1, Max: 8, Samples: 3, Windows: 2, Cooldown: 1,
		Target: 100 * time.Millisecond, Gain: 0.05, Saturation: 0.90,
	})
	if err != nil {
		log.Fatal(err)
	}

	group := qorvyx.Observation{
		ApplicationID: "orders", InstanceID: "worker-1", TaskGroupID: "fulfillment",
		EffectiveLimit: 2, QueuedTasks: 10,
	}
	cpu := 0.45
	for i, completed := range []int{10, 12, 12} {
		group.ObservationID = fmt.Sprintf("obs-%d", i+1)
		group.RunningTasks = group.EffectiveLimit
		decision, err := controller.Decide(group, qorvyx.Metrics{
			Completed: completed, Interval: 180 * time.Millisecond,
			P95: 60 * time.Millisecond, CPU: &cpu,
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(decision.Limit, decision.Reason)
		// Simulate an executor that applies each recommendation immediately.
		group.EffectiveLimit = decision.Limit
	}
	// Output:
	// 3 probe
	// 3 evaluating
	// 3 gain_confirmed
}
