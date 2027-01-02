package control

import (
	"errors"
	"math"
	"sync"
	"time"
)

type Config struct {
	ExperimentalRecovery                 bool
	Min, Max, Samples, Windows, Cooldown int
	Target                               time.Duration
	Gain, Saturation                     float64
}

type Metrics struct {
	Completed     int
	Interval, P95 time.Duration
	CPU           *float64
}

type probe struct {
	headroom           bool
	baseline           float64
	completed, seconds float64
	windows            int
	slow, occupied     bool
}

type group struct {
	recovering                      bool
	expected, wait, pressure, retry int
	trial                           probe
}

type groupKey struct{ application, instance, taskGroup string }

type Adaptive struct {
	config Config
	groups sync.Map // groupKey -> *groupState
}

type groupState struct {
	mu      sync.Mutex
	history group
}

func NewAdaptive(c Config) (*Adaptive, error) {
	if c.Min < 1 || c.Max < c.Min || c.Samples < 1 || c.Windows < 1 || c.Cooldown < 0 || c.Target <= 0 ||
		!(c.Gain >= 0 && c.Saturation > 0 && c.Saturation <= 1) || math.IsInf(c.Gain, 1) {
		return nil, errors.New("invalid adaptive parameters")
	}
	return &Adaptive{config: c}, nil
}

func (a *Adaptive) Decide(o Observation, m Metrics) (Decision, error) {
	if err := o.validate(); err != nil {
		return Decision{}, err
	}
	if m.Interval <= 0 || m.Completed < 0 || m.P95 < 0 {
		return Decision{}, errors.New("interval must be positive and count and latency non-negative")
	}
	if m.CPU != nil && (*m.CPU < 0 || math.IsNaN(*m.CPU) || math.IsInf(*m.CPU, 0)) {
		return Decision{}, errors.New("CPU must be finite and non-negative")
	}
	key := groupKey{o.Ref.ApplicationID, o.Ref.InstanceID, o.Ref.TaskGroupID}
	entry, ok := a.groups.Load(key)
	if !ok {
		entry, _ = a.groups.LoadOrStore(key, &groupState{})
	}
	state := entry.(*groupState)
	state.mu.Lock()
	defer state.mu.Unlock()
	limit, reason := state.history.decide(a.config, o, m)
	return Decision{Observation: o.Ref, Limit: limit, Reason: reason}, nil
}

func (g *group) decide(c Config, o Observation, m Metrics) (int, string) {
	n := o.EffectiveLimit
	if g.expected != 0 && g.expected != n {
		*g = group{expected: n}
		return n, "effective_limit_changed"
	}
	g.expected = n
	if m.Completed < c.Samples || m.P95 == 0 || m.CPU == nil {
		g.recovering = false
		g.pressure = 0
		if g.trial.baseline > 0 {
			*g = group{expected: n, wait: c.Cooldown}
		}
		return n, "insufficient_data"
	}
	if n < c.Min || n > c.Max {
		*g = group{expected: min(max(n, c.Min), c.Max), wait: c.Cooldown}
		return g.expected, "bounds"
	}
	if g.wait > 0 {
		g.wait--
		return n, "cooldown"
	}
	hot := *m.CPU >= c.Saturation
	slow := m.P95 > c.Target
	if g.trial.baseline > 0 {
		p := &g.trial
		p.headroom = p.headroom && !hot && !slow && o.RunningTasks == n && o.QueuedTasks > 0
		p.completed += float64(m.Completed)
		p.seconds += m.Interval.Seconds()
		p.windows++
		p.slow = p.slow || slow
		p.occupied = p.occupied || o.RunningTasks >= n || o.QueuedTasks > 0
		if p.windows < c.Windows {
			return n, "evaluating"
		}
		reason := p.result(c.Gain, hot)
		if reason == "gain_confirmed" && p.headroom && n < c.Max && c.Windows >= 2 {
			// Start a fresh evaluation using the last confirmed window as reference.
			g.expected = n + 1
			g.trial = probe{baseline: float64(m.Completed) / m.Interval.Seconds(), headroom: true}
			return n + 1, "recovery_probe"
		}
		recovering := g.recovering && n < c.Max
		*g = group{expected: n, wait: c.Cooldown}
		g.recovering = recovering
		if reason != "gain_confirmed" {
			g.expected--
			// Count cooldown toward the retry delay. Pressure can still reduce the limit.
			g.retry = max(0, c.Windows-c.Cooldown)
		}
		return g.expected, reason
	}
	if hot && slow {
		g.pressure++
		if g.pressure >= c.Windows && n > c.Min {
			*g = group{recovering: c.ExperimentalRecovery, expected: n - 1, wait: c.Cooldown}
			return n - 1, "sustained_pressure"
		}
		return n, "pressure"
	}
	g.pressure = 0
	if g.retry > 0 {
		g.retry--
		return n, "probe_backoff"
	}
	if o.QueuedTasks > 0 && o.RunningTasks == n && n < c.Max && !hot && !slow {
		g.expected = n + 1
		g.trial = probe{headroom: g.recovering, baseline: float64(m.Completed) / m.Interval.Seconds()}
		return n + 1, "probe"
	}
	return n, "stable"
}

func (p probe) result(gain float64, hot bool) string {
	if p.slow {
		return "probe_latency"
	}
	if !p.occupied {
		return "probe_underused"
	}
	if p.completed/p.seconds < p.baseline+p.baseline*gain {
		if hot {
			return "probe_saturated_no_gain"
		}
		return "probe_no_gain"
	}
	return "gain_confirmed"
}
