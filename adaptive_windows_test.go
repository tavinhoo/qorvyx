package qorvyx

import (
	"math"
	"strconv"
	"sync"
	"testing"
	"time"
)

func windowController(t *testing.T) *Adaptive {
	t.Helper()
	a, err := NewAdaptive(AdaptiveConfig{Min: 1, Max: 8, Samples: 3, Windows: 2, Cooldown: 1, Target: 100 * time.Millisecond, Gain: .1, Saturation: .9})
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestAdaptiveWindows(t *testing.T) {
	type step struct {
		limit, count int
		duration     time.Duration
		cpu          float64
		latency      time.Duration
		want         int
		reason       string
	}
	const second = time.Second
	const target = 100 * time.Millisecond
	probe := step{2, 10, second, .4, target, 3, "probe"}
	evaluate := step{3, 11, second, .4, target, 3, "evaluating"}
	confirm := step{3, 11, second, .4, target, 3, "gain_confirmed"}
	hold := step{3, 10, second, .4, target, 3, "cooldown"}
	pressure := step{2, 10, second, .9, target + 1, 2, "pressure"}
	invalid := step{3, 10, 0, .4, target, 0, "error"}
	for name, steps := range map[string][]step{
		"negative count":   {probe, evaluate, {3, -1, second, .4, target, 0, "error"}, confirm},
		"negative latency": {probe, evaluate, {3, 11, second, .4, -1, 0, "error"}, confirm},
		"negative cpu":     {probe, evaluate, {3, 11, second, -.1, target, 0, "error"}, confirm},
		"nan cpu":          {probe, evaluate, {3, 11, second, math.NaN(), target, 0, "error"}, confirm},
		"invalid mismatch": {probe, evaluate, {4, 11, -1, .4, target, 0, "error"}, confirm},
		"saturation alone": {{2, 10, second, 1.1, target, 2, "stable"}, {2, 10, second, .95, target, 2, "stable"}},
		"pressure gap":     {pressure, {2, 0, second, .9, 0, 2, "insufficient_data"}, pressure},
		"load falls":       {probe, {3, 16, second, .4, target, 3, "evaluating"}, {3, 4, second, .95, target, 2, "probe_saturated_no_gain"}},

		"unequal windows":        {probe, {3, 20, second, .4, target, 3, "evaluating"}, {3, 80, 9 * second, .4, target, 2, "probe_no_gain"}},
		"reference duration":     {{2, 20, 2 * second, .4, target, 3, "probe"}, evaluate, confirm, hold},
		"rejected then delayed":  {probe, {2, 40, second, .4, target, 2, "effective_limit_changed"}, {3, 30, second, .4, target, 3, "effective_limit_changed"}},
		"substituted":            {probe, {4, 40, second, .4, target, 4, "effective_limit_changed"}},
		"invalid interval":       {probe, evaluate, invalid, confirm},
		"nonfinite cpu":          {probe, {3, 10, second, math.Inf(1), target, 0, "error"}, evaluate, confirm},
		"pressure follows limit": {pressure, {3, 10, second, .9, target + 1, 3, "effective_limit_changed"}},
		"noise":                  {pressure, {2, 10, second, .9, target, 2, "stable"}, pressure, {2, 10, second, .91, target + 1, 1, "sustained_pressure"}},
		"latency spike":          {probe, {3, 12, second, .4, target + 1, 3, "evaluating"}, {3, 12, second, .4, target, 2, "probe_latency"}},
		"flat retry":             {probe, evaluate, {3, 9, second, .4, target, 2, "probe_no_gain"}, {2, 10, second, .4, target, 2, "cooldown"}, {2, 10, second, .4, target, 2, "probe_backoff"}, probe},
		"missing cpu":            {probe, evaluate, {3, 10, second, -1, target, 3, "insufficient_data"}, hold},
		"missing p95":            {probe, evaluate, {3, 10, second, .4, 0, 3, "insufficient_data"}, hold},
		"few completions":        {probe, evaluate, {3, 2, second, .4, target, 3, "insufficient_data"}, hold},
	} {
		t.Run(name, func(t *testing.T) {
			a := windowController(t)
			for i, s := range steps {
				o := Observation{"app", "instance", "group", strconv.Itoa(i), s.limit, s.limit, 2}
				m := Metrics{Completed: s.count, Interval: s.duration, CPU: &s.cpu, P95: s.latency}
				if s.cpu == -1 {
					m.CPU = nil
				}
				d, err := a.Decide(o, m)
				if s.reason == "error" && err != nil && d == (Decision{}) {
					continue
				}
				if err != nil || d.Limit != s.want || d.Reason != s.reason {
					t.Fatalf("step %d: got %+v, %v, want %d %s", i, d, err, s.want, s.reason)
				}
			}
		})
	}
}

func TestConcurrentGroupsDrain(t *testing.T) {
	a := windowController(t)
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			o := Observation{strconv.Itoa(i / 8), strconv.Itoa(i / 4 % 2), strconv.Itoa(i % 4), "1", 2, 2, 2}
			cpu := .5
			m := Metrics{Completed: 10, Interval: time.Second, CPU: &cpu, P95: time.Millisecond}
			d, err := a.Decide(o, m)
			if err != nil || d.Reason != "probe" {
				t.Errorf("probe: %+v %v", d, err)
				return
			}
			o.EffectiveLimit, o.RunningTasks, o.QueuedTasks = 3, 1, 0
			m.Completed = 20
			for j, want := range []string{"evaluating", "probe_underused"} {
				o.ObservationID = strconv.Itoa(j + 2)
				d, err = a.Decide(o, m)
				if err != nil || d.Reason != want {
					t.Errorf("drain: %+v %v", d, err)
				}
			}
		}()
	}
	wg.Wait()
}
