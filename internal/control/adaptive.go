package control

import (
	"errors"
	"sync"
	"time"
)

type Config struct {
	Min, Max, Samples, Windows, Cooldown int
	Target                               time.Duration
	Gain, Saturation                     float64
}

type Metrics struct {
	Completed     int
	Interval, P95 time.Duration
	CPU           *float64
}

type group struct {
	expected, wait, pressure, windows int
	baseline, sum                     float64
}

type Adaptive struct {
	mu     sync.Mutex
	config Config
	groups map[ObservationRef]*group
}

func NewAdaptive(c Config) (*Adaptive, error) {
	if c.Min < 1 || c.Max < c.Min || c.Samples < 1 || c.Windows < 1 || c.Cooldown < 0 || c.Target <= 0 || !(c.Gain >= 0 && c.Saturation > 0 && c.Saturation <= 1) {
		return nil, errors.New("invalid adaptive parameters")
	}
	return &Adaptive{config: c, groups: make(map[ObservationRef]*group)}, nil
}

func (a *Adaptive) Decide(o Observation, m Metrics) (Decision, error) {
	if err := o.validate(); err != nil {
		return Decision{}, err
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	key := o.Ref
	key.ObservationID = ""
	g := a.groups[key]
	if g == nil {
		g = &group{}
		a.groups[key] = g
	}
	c := a.config
	n := o.EffectiveLimit
	hold := func(reason string) Decision { return Decision{Observation: o.Ref, Limit: n, Reason: reason} }
	change := func(limit int, reason string) Decision {
		*g = group{expected: limit, wait: c.Cooldown}
		return Decision{Observation: o.Ref, Limit: limit, Reason: reason}
	}
	if g.expected != 0 && g.expected != n {
		*g = group{}
		return hold("effective_limit_changed"), nil
	}
	if m.Completed < c.Samples || m.Interval <= 0 || m.P95 <= 0 || m.CPU == nil || !(*m.CPU >= 0) {
		g.pressure = 0
		return hold("insufficient_data"), nil
	}
	if n < c.Min || n > c.Max {
		return change(min(max(n, c.Min), c.Max), "bounds"), nil
	}
	if g.wait > 0 {
		g.wait--
		return hold("cooldown"), nil
	}
	hot := *m.CPU >= c.Saturation
	slow := m.P95 > c.Target
	rate := float64(m.Completed) / m.Interval.Seconds()
	if g.windows > 0 {
		g.sum += rate
		g.windows++
		if slow {
			g.pressure++
		}
		if g.windows <= c.Windows {
			return hold("evaluating"), nil
		}
		if g.pressure > 0 {
			return change(n-1, "probe_latency"), nil
		}
		gain := g.sum/float64(c.Windows)/g.baseline - 1
		if hot && gain < c.Gain {
			return change(n-1, "probe_saturated_no_gain"), nil
		}
		if gain < c.Gain {
			return change(n-1, "probe_no_gain"), nil
		}
		return change(n, "gain_confirmed"), nil
	}
	if hot && slow {
		g.pressure++
		if g.pressure >= c.Windows && n > c.Min {
			return change(n-1, "sustained_pressure"), nil
		}
		return hold("pressure"), nil
	}
	g.pressure = 0
	if o.QueuedTasks > 0 && o.RunningTasks >= n && n < c.Max && !hot && !slow {
		*g = group{expected: n + 1, baseline: rate, windows: 1}
		return Decision{Observation: o.Ref, Limit: n + 1, Reason: "probe"}, nil
	}
	return hold("stable"), nil
}
