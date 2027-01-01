package qorvyx

import (
	"testing"
	"time"
)

func TestAdaptive(t *testing.T) {
	for _, tc := range []struct {
		count  int
		reason string
		limit  int
	}{{15, "gain_confirmed", 3}, {10, "probe_no_gain", 2}, {0, "insufficient_data", 2}, {-1, "sustained_pressure", 1}} {
		a, err := NewAdaptive(AdaptiveConfig{Min: 1, Max: 5, Samples: 3, Windows: 2, Cooldown: 1, Target: time.Second, Gain: .1, Saturation: .9})
		if err != nil {
			t.Fatal(err)
		}
		o := Observation{"app", "instance", "group", "1", 2, 2, 1}
		cpu := .4
		m := Metrics{Completed: 10, Interval: time.Second, P95: time.Millisecond, CPU: &cpu}
		if tc.count <= 0 {
			m.Completed = 0
		}
		if tc.count < 0 {
			m.Completed = 10
			m.P95 = 2 * time.Second
			cpu = 1
		}
		for i := 0; i < 3; i++ {
			d, err := a.Decide(o, m)
			if err != nil {
				t.Fatal(err)
			}
			if i == 0 && tc.count > 0 && d.Limit != 3 {
				t.Fatal(d)
			}
			if ((tc.count < 0 && i == 1) || (tc.count >= 0 && i == 2)) && (d.Limit != tc.limit || d.Reason != tc.reason) {
				t.Fatal(tc, d)
			}
			o.EffectiveLimit = d.Limit
			if tc.count > 0 {
				m.Completed = tc.count
			}
		}
	}
}
