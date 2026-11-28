package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/tavinhoo/qorvyx/internal/control"
	"github.com/tavinhoo/qorvyx/internal/transport/httpapi"
)

const observationJSON = `{
	"application_id": "demo-worker",
	"instance_id": "local-1",
	"task_group_id": "batch",
	"observation_id": "obs-1",
	"effective_limit": 2,
	"running_tasks": 2,
	"queued_tasks": 4
}`

func TestPostObservation(t *testing.T) {
	handler := httpapi.NewHandler(control.FixedBaseline{Limit: 4})
	tests := []struct {
		name          string
		body          string
		contentType   string
		observationID string
	}{
		{"valid observation", observationJSON, "application/json", "obs-1"},
		{
			"running tasks above effective limit",
			strings.NewReplacer(`"running_tasks": 2`, `"running_tasks": 5`, `"queued_tasks": 4`, `"queued_tasks": 0`, "obs-1", "obs-2").Replace(observationJSON),
			"application/json; charset=utf-8",
			"obs-2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := postObservation(handler, tt.contentType, tt.body)
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200. Body: %s", response.Code, response.Body)
			}
			if got := response.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}

			want := map[string]any{
				"application_id": "demo-worker",
				"instance_id":    "local-1",
				"task_group_id":  "batch",
				"observation_id": tt.observationID,
				"limit":          float64(4),
				"reason":         "fixed_baseline",
			}
			var got map[string]any
			if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("decision = %v, want %v", got, want)
			}
		})
	}
}

func TestPostObservationRejectsInvalidRequest(t *testing.T) {
	handler := httpapi.NewHandler(control.FixedBaseline{Limit: 4})
	tests := []struct {
		name        string
		body        string
		contentType string
		status      int
		message     string
	}{
		{"malformed", `{"application_id":`, "application/json", 400, "invalid observation JSON"},
		{"extra JSON value", observationJSON + "{}", "application/json", 400, "invalid observation JSON"},
		{"missing ID", strings.Replace(observationJSON, `"observation_id": "obs-1",`, "", 1), "application/json", 400, "observation ID is required"},
		{"nonpositive effective limit", strings.Replace(observationJSON, `"effective_limit": 2`, `"effective_limit": 0`, 1), "application/json", 400, "effective limit must be positive"},
		{"negative running tasks", strings.Replace(observationJSON, `"running_tasks": 2`, `"running_tasks": -1`, 1), "application/json", 400, "running tasks must be non-negative"},
		{"noninteger queued tasks", strings.Replace(observationJSON, `"queued_tasks": 4`, `"queued_tasks": 1.5`, 1), "application/json", 400, "invalid observation JSON"},
		{"missing count", strings.Replace(observationJSON, `"running_tasks": 2,`, "", 1), "application/json", 400, "required integers"},
		{"null count", strings.Replace(observationJSON, `"queued_tasks": 4`, `"queued_tasks": null`, 1), "application/json", 400, "required integers"},
		{"oversized", observationJSON + strings.Repeat(" ", 4096), "application/json", 413, "exceeds 4 KiB"},
		{"unsupported media type", observationJSON, "text/plain", 415, "Content-Type must be application/json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := postObservation(handler, tt.contentType, tt.body)
			if response.Code != tt.status {
				t.Fatalf("status = %d, want %d. Body: %s", response.Code, tt.status, response.Body)
			}
			var body struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(body.Error, tt.message) {
				t.Errorf("error = %q, want it to contain %q", body.Error, tt.message)
			}
		})
	}
}

func postObservation(handler http.Handler, contentType, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/v1/observations", strings.NewReader(body))
	request.Header.Set("Content-Type", contentType)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}
