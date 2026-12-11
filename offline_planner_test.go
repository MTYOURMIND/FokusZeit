package main

import (
	"testing"
	"time"
)

func TestOfflinePlannerPersistsTaskMetadataAndDeviceID(t *testing.T) {
	dir := t.TempDir()
	e, err := NewEngine(dir)
	if err != nil {
		t.Fatal(err)
	}
	device := e.Snapshot().State.DeviceID
	if device == "" {
		t.Fatal("missing device identity")
	}
	due := "2026-12-16T18:30:00Z"
	r, err := e.Action(ActionRequest{Action: "task_add", Title: "ME343 Python", DueAt: due, Note: "Quiz preparation", Priority: "high"})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.State.Tasks) != 1 || r.State.Tasks[0].CreatedAt == "" || r.State.Tasks[0].DueAt != due {
		t.Fatalf("task metadata missing: %+v", r.State.Tasks)
	}
	id := r.State.Tasks[0].ID
	_, err = e.Action(ActionRequest{Action: "task_toggle", ID: id})
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewEngine(dir)
	if err != nil {
		t.Fatal(err)
	}
	s := reloaded.Snapshot().State
	if s.DeviceID != device || !s.Tasks[0].Done || s.Tasks[0].CompletedAt == "" {
		t.Fatalf("reload lost data: %+v", s.Tasks)
	}
	if _, err = e.Action(ActionRequest{Action: "task_edit", ID: id, Title: "Bad", DueAt: "not-a-date"}); err == nil {
		t.Fatal("accepted invalid deadline")
	}
	// Ensure the next day is not silently counted as study time.
	if s.Timer.Running {
		t.Fatal("reloaded timer must be paused")
	}
	if _, err := time.Parse(time.RFC3339, s.Tasks[0].DueAt); err != nil {
		t.Fatal(err)
	}
}
