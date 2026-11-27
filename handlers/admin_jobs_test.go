package handlers

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/riverqueue/river/rivertype"
)

func TestJobDataActionsAndJSON(t *testing.T) {
	tests := []struct {
		state                        rivertype.JobState
		run, restart, cancel, delete bool
	}{
		{rivertype.JobStateAvailable, false, false, true, true},
		{rivertype.JobStateRunning, false, false, true, false},
		{rivertype.JobStatePending, true, false, true, true},
		{rivertype.JobStateRetryable, true, false, true, true},
		{rivertype.JobStateScheduled, true, false, true, true},
		{rivertype.JobStateCancelled, false, true, false, true},
		{rivertype.JobStateCompleted, false, true, false, true},
		{rivertype.JobStateDiscarded, false, true, false, true},
	}
	for _, tt := range tests {
		t.Run(string(tt.state), func(t *testing.T) {
			data := newJobData(&rivertype.JobRow{State: tt.state, EncodedArgs: []byte(`{}`), Metadata: []byte(`{}`)})
			if data.CanRun != tt.run || data.CanRestart != tt.restart || data.CanCancel != tt.cancel || data.CanDelete != tt.delete {
				t.Fatalf("unexpected action flags: %+v", data)
			}
			raw, err := json.Marshal(data)
			if err != nil {
				t.Fatal(err)
			}
			var props map[string]any
			if err := json.Unmarshal(raw, &props); err != nil {
				t.Fatal(err)
			}
			for _, key := range []string{"AttemptedBy", "Errors", "Tags", "UniqueStates"} {
				if _, ok := props[key].([]any); !ok {
					t.Errorf("%s should be an array: %s", key, raw)
				}
			}
		})
	}
}

func TestJobDataPreservesRiverWireFields(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	job := &rivertype.JobRow{
		State: rivertype.JobStateRetryable, EncodedArgs: []byte(`{"number":1}`), Metadata: []byte(`{"ok":true}`),
		Errors:       []rivertype.AttemptError{{At: at, Attempt: 2, Error: "failure", Trace: "trace"}},
		UniqueStates: []rivertype.JobState{rivertype.JobStateAvailable},
	}
	raw, err := json.Marshal(newJobData(job))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	wantErrors := []any{map[string]any{"at": "2026-01-02T03:04:05Z", "attempt": float64(2), "error": "failure", "trace": "trace"}}
	if !reflect.DeepEqual(got["Errors"], wantErrors) || !reflect.DeepEqual(got["UniqueStates"], []any{"available"}) ||
		!reflect.DeepEqual(got["Args"], map[string]any{"number": float64(1)}) ||
		!reflect.DeepEqual(got["Metadata"], map[string]any{"ok": true}) || got["AttemptedAt"] != nil || got["FinalizedAt"] != nil {
		t.Fatalf("unexpected job wire data: %s", raw)
	}
}
