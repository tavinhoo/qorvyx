package control

import (
	"testing"
	"time"
)

func TestRecovery(t *testing.T) {
	for _, signal := range []string{"default", "clear", "hot", "idle", "empty", "missing", "slow", "changed"} {
		t.Run(signal, func(t *testing.T) {
			c := Config{Min: 1, Max: 8, Samples: 3, Windows: 2, Cooldown: 1, Target: 85 * time.Millisecond, Gain: .05, Saturation: .9, ExperimentalRecovery: signal != "default"}
			var g group
			cpu := 1.
			m := Metrics{Completed: 10, Interval: time.Second, P95: 100 * time.Millisecond, CPU: &cpu}
			o := Observation{EffectiveLimit: 5, RunningTasks: 5, QueuedTasks: 10}
			check := func(reason string, limit int) {
				t.Helper()
				n, r := g.decide(c, o, m)
				if r != reason || n != limit {
					t.Fatalf("got %d %s, want %d %s", n, r, limit, reason)
				}
				o.EffectiveLimit = n
				o.RunningTasks = n
			}
			check("pressure", 5)
			check("sustained_pressure", 4)
			cpu = .5
			m.P95 = 50 * time.Millisecond
			check("cooldown", 4)
			check("probe", 5)
			m.Completed = 15
			switch signal {
			case "hot":
				cpu = .91
			case "idle":
				o.RunningTasks = 4
			case "empty":
				o.QueuedTasks = 0
			case "missing":
				m.CPU = nil
				check("insufficient_data", 5)
				return
			case "changed":
				o.EffectiveLimit = 4
				check("effective_limit_changed", 4)
				return
			case "slow":
				m.P95 = 90 * time.Millisecond
			}
			check("evaluating", 5)
			cpu = .5
			m.P95 = 50 * time.Millisecond
			o.QueuedTasks = 10
			switch signal {
			case "slow":
				check("probe_latency", 4)
			case "clear":
				check("recovery_probe", 6)
				cpu = 1
				m.P95 = 100 * time.Millisecond
				check("evaluating", 6)
				check("probe_latency", 5)
				check("cooldown", 5)
				check("pressure", 5)
				check("sustained_pressure", 4)
			default:
				check("gain_confirmed", 5)
				check("cooldown", 5)
			}
		})
	}
}
