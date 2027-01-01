package qorvyx

import "github.com/tavinhoo/qorvyx/internal/control"

type AdaptiveConfig = control.Config
type Metrics = control.Metrics

// Adaptive tracks ordered windows independently for each application, instance and group.
type Adaptive struct{ policy *control.Adaptive }

func NewAdaptive(c AdaptiveConfig) (*Adaptive, error) {
	p, err := control.NewAdaptive(c)
	if err != nil {
		return nil, err
	}
	return &Adaptive{policy: p}, nil
}

func (a *Adaptive) Decide(o Observation, m Metrics) (Decision, error) {
	d, err := a.policy.Decide(control.Observation{
		Ref:            control.ObservationRef{ApplicationID: o.ApplicationID, InstanceID: o.InstanceID, TaskGroupID: o.TaskGroupID, ObservationID: o.ObservationID},
		EffectiveLimit: o.EffectiveLimit, RunningTasks: o.RunningTasks, QueuedTasks: o.QueuedTasks,
	}, m)
	return Decision{Limit: d.Limit, Reason: d.Reason}, err
}
