package control

import "errors"

// FixedBaseline returns the same configured limit for every valid observation.
type FixedBaseline struct {
	Limit int // A positive maximum number of concurrent tasks.
}

// Decide validates the baseline and observation, then returns the configured limit.
func (b FixedBaseline) Decide(observation Observation) (Decision, error) {
	if b.Limit < 1 {
		return Decision{}, errors.New("fixed baseline limit must be positive")
	}
	if err := observation.validate(); err != nil {
		return Decision{}, err
	}

	return Decision{
		Observation: observation.Ref,
		Limit:       b.Limit,
		Reason:      "fixed_baseline",
	}, nil
}
