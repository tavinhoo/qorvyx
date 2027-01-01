package qorvyx

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

func BenchmarkDecide(b *testing.B) {
	for _, name := range []string{"Hold", "Probe", "Groups", "Parallel"} {
		b.Run(name, func(b *testing.B) {
			config := AdaptiveConfig{Min: 1, Max: 8, Samples: 3, Windows: 2, Cooldown: 2, Target: 100 * time.Millisecond, Gain: .05, Saturation: .9}
			a, err := NewAdaptive(config)
			if err != nil {
				b.Fatal(err)
			}
			cpu := .4
			m := Metrics{Completed: 10, Interval: time.Second, P95: time.Millisecond, CPU: &cpu}
			groups := make([]Observation, 64)
			for i := range groups {
				groups[i] = Observation{ApplicationID: "app", InstanceID: "instance", TaskGroupID: strconv.Itoa(i), ObservationID: "warmup", EffectiveLimit: 2, RunningTasks: 2}
				if _, err := a.Decide(groups[i], m); err != nil {
					b.Fatal(err)
				}
			}
			// A flat rate cycles through probe, evaluation, rollback and cooldown.
			if name == "Probe" {
				groups[0].QueuedTasks = 1
			}
			ids := make([]string, b.N)
			for i := range ids {
				ids[i] = strconv.Itoa(i)
			}
			run := func(i int, id string) {
				o := &groups[i]
				o.ObservationID = id
				d, err := a.Decide(*o, m)
				if err != nil {
					b.Error(err)
					return
				}
				o.EffectiveLimit = d.Limit
				o.RunningTasks = d.Limit
			}
			b.ReportAllocs()
			b.ResetTimer()
			switch name {
			case "Parallel":
				var wg sync.WaitGroup
				for i := range groups {
					wg.Add(1)
					go func() {
						defer wg.Done()
						for j := i; j < len(ids); j += len(groups) {
							run(i, ids[j])
						}
					}()
				}
				wg.Wait()
			case "Groups":
				for j, id := range ids {
					run(j%len(groups), id)
				}
			default:
				for _, id := range ids {
					run(0, id)
				}
			}
		})
	}
}
