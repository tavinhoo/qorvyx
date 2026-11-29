// Package qorvyx recommends concurrency limits for application task groups.
package qorvyx

import "github.com/tavinhoo/qorvyx/internal/control"

// Observation is a snapshot of a task group on one application instance.
// All four IDs are required. The observation ID identifies the snapshot
// within its application, instance, and task group.
type Observation struct {
	ApplicationID string
	InstanceID    string
	TaskGroupID   string
	ObservationID string

	EffectiveLimit int // Current concurrency limit. Must be positive.
	RunningTasks   int // Tasks currently executing. May exceed EffectiveLimit.
	QueuedTasks    int // Tasks waiting to execute.
}

// Decision is the recommendation for the submitted observation.
type Decision struct {
	Limit  int    // Recommended maximum number of concurrent tasks.
	Reason string // Identifier for the reason behind the recommendation.
}

// FixedBaseline recommends the same configured limit for every valid observation.
type FixedBaseline struct {
	Limit int // Configured concurrency limit. Must be positive.
}

// Decide validates the configured limit and the observation, then returns the
// fixed limit with reason "fixed_baseline". Task counts must be non-negative.
func (b FixedBaseline) Decide(observation Observation) (Decision, error) {
	baseline := control.FixedBaseline{Limit: b.Limit}
	decision, err := baseline.Decide(control.Observation{
		Ref: control.ObservationRef{
			ApplicationID: observation.ApplicationID,
			InstanceID:    observation.InstanceID,
			TaskGroupID:   observation.TaskGroupID,
			ObservationID: observation.ObservationID,
		},
		EffectiveLimit: observation.EffectiveLimit,
		RunningTasks:   observation.RunningTasks,
		QueuedTasks:    observation.QueuedTasks,
	})
	if err != nil {
		return Decision{}, err
	}

	return Decision{Limit: decision.Limit, Reason: decision.Reason}, nil
}
