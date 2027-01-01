package qorvyx

import "github.com/tavinhoo/qorvyx/internal/control"

// AdaptiveConfig sets concurrency bounds, minimum completions per window,
// evaluation and cooldown window counts, a p95 target and fractional thresholds.
type AdaptiveConfig = control.Config

// Metrics describes one non-overlapping interval. Zero P95 and nil CPU indicate
// missing measurements. CPU is a fraction of capacity and may exceed one.
type Metrics = control.Metrics

// Adaptive tracks ordered windows independently for each application, instance and group.
type Adaptive struct{ policy *control.Adaptive }

// NewAdaptive creates a controller that retains group history for its lifetime.
func NewAdaptive(c AdaptiveConfig) (*Adaptive, error) {
	p, err := control.NewAdaptive(c)
	if err != nil {
		return nil, err
	}
	return &Adaptive{policy: p}, nil
}

// Decide is safe across groups. Serialize calls per group in measurement order.
// Report the actual limit for the entire interval. Invalid input returns an
// error without changing history. A missing sample cancels a pending probe.
func (a *Adaptive) Decide(o Observation, m Metrics) (Decision, error) {
	d, err := a.policy.Decide(control.Observation{
		Ref: control.ObservationRef{
			ApplicationID: o.ApplicationID,
			InstanceID:    o.InstanceID,
			TaskGroupID:   o.TaskGroupID,
			ObservationID: o.ObservationID,
		},
		EffectiveLimit: o.EffectiveLimit,
		RunningTasks:   o.RunningTasks,
		QueuedTasks:    o.QueuedTasks,
	}, m)
	return Decision{Limit: d.Limit, Reason: d.Reason}, err
}
