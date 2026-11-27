package control

import (
	"errors"
	"strings"
)

// ObservationRef identifies one observation within an application, instance, and task group.
type ObservationRef struct {
	ApplicationID string
	InstanceID    string
	TaskGroupID   string
	ObservationID string // Unique within the application, instance, and task group.
}

// Observation is a snapshot of one task group on one application instance.
type Observation struct {
	Ref            ObservationRef
	EffectiveLimit int // Maximum concurrent tasks currently allowed by the executor.
	RunningTasks   int // Number of tasks currently executing.
	QueuedTasks    int // Number of tasks waiting to execute.
}

func (o Observation) validate() error {
	switch {
	case strings.TrimSpace(o.Ref.ApplicationID) == "":
		return errors.New("application ID is required")
	case strings.TrimSpace(o.Ref.InstanceID) == "":
		return errors.New("instance ID is required")
	case strings.TrimSpace(o.Ref.TaskGroupID) == "":
		return errors.New("task group ID is required")
	case strings.TrimSpace(o.Ref.ObservationID) == "":
		return errors.New("observation ID is required")
	case o.EffectiveLimit < 1:
		return errors.New("effective limit must be positive")
	case o.RunningTasks < 0:
		return errors.New("running tasks must be non-negative")
	case o.QueuedTasks < 0:
		return errors.New("queued tasks must be non-negative")
	}
	return nil
}

// Decision recommends a concurrency limit in response to one observation.
type Decision struct {
	Observation ObservationRef
	Limit       int // Maximum number of tasks to allow concurrently.
	Reason      string
}
