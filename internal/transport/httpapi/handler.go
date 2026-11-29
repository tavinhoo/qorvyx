package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/tavinhoo/qorvyx/internal/control"
)

const maxObservationBytes = 4 * 1024

// Decider computes a decision for an observation.
type Decider interface {
	Decide(control.Observation) (control.Decision, error)
}

type observationRef struct {
	ApplicationID string `json:"application_id"`
	InstanceID    string `json:"instance_id"`
	TaskGroupID   string `json:"task_group_id"`
	ObservationID string `json:"observation_id"`
}

type observationRequest struct {
	observationRef
	EffectiveLimit int  `json:"effective_limit"`
	RunningTasks   *int `json:"running_tasks"`
	QueuedTasks    *int `json:"queued_tasks"`
}

type decisionResponse struct {
	observationRef
	Limit  int    `json:"limit"`
	Reason string `json:"reason"`
}

type errorResponse struct {
	Error string `json:"error"`
}

// NewHandler serves the v1 observations endpoint.
func NewHandler(decider Decider) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/observations", func(w http.ResponseWriter, r *http.Request) {
		observe(w, r, decider)
	})
	return mux
}

func observe(w http.ResponseWriter, r *http.Request, decider Decider) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, errorResponse{"Content-Type must be application/json"})
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxObservationBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeJSON(w, http.StatusRequestEntityTooLarge, errorResponse{"request body exceeds 4 KiB"})
			return
		}
		writeJSON(w, http.StatusBadRequest, errorResponse{"could not read request body"})
		return
	}

	var input observationRequest
	if err := json.Unmarshal(body, &input); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{"invalid observation JSON: " + err.Error()})
		return
	}
	// A missing or null count must be distinguishable from a reported zero.
	if input.RunningTasks == nil || input.QueuedTasks == nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{"running_tasks and queued_tasks are required integers"})
		return
	}

	decision, err := decider.Decide(control.Observation{
		Ref:            control.ObservationRef(input.observationRef),
		EffectiveLimit: input.EffectiveLimit,
		RunningTasks:   *input.RunningTasks,
		QueuedTasks:    *input.QueuedTasks,
	})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, decisionResponse{
		observationRef: observationRef(decision.Observation),
		Limit:          decision.Limit,
		Reason:         decision.Reason,
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
