package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// These tests cover user-visible guarantees: persistence, honest save status,
// double confirmation, correct time accounting and safe recovery.
func testEngine(t *testing.T) (*Engine, *time.Time) {
	t.Helper()
	e, err := NewEngine(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.FixedZone("TRT", 3*60*60))
	e.now = func() time.Time { return now }
	e.lastTick, e.lastSave = now, now
	return e, &now
}

func actionOK(t *testing.T, e *Engine, req ActionRequest) Response {
	t.Helper()
	r, err := e.Action(req)
	if err != nil {
		t.Fatalf("%s: %v", req.Action, err)
	}
	return r
}

func advanceBy(t *testing.T, e *Engine, now *time.Time, duration time.Duration) {
	t.Helper()
	for duration > 0 {
		step := time.Second
		if duration < step {
			step = duration
		}
		*now = now.Add(step)
		if err := e.Tick(*now); err != nil {
			t.Fatal(err)
		}
		duration -= step
	}
}

func TestSnapshotSampleAgePreservesTimerAndDisk(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 5*time.Second)
	stateBefore, err := json.Marshal(e.state)
	if err != nil {
		t.Fatal(err)
	}
	diskBefore, err := os.ReadFile(filepath.Join(e.dir, "state.json"))
	if err != nil {
		t.Fatal(err)
	}
	lastTick := e.lastTick
	for _, sample := range []struct {
		age  time.Duration
		want int64
	}{
		{-time.Millisecond, 0},
		{0, 0},
		{237*time.Millisecond + 999*time.Microsecond, 237},
		{10 * time.Second, 10000},
		{10*time.Second + time.Nanosecond, 0},
	} {
		*now = lastTick.Add(sample.age)
		response := e.Snapshot()
		if response.TimerSampleAgeMs != sample.want || response.Now != stamp(*now) {
			t.Fatalf("age %v: got sample age %d at %s", sample.age, response.TimerSampleAgeMs, response.Now)
		}
		encoded, err := json.Marshal(response.State)
		if err != nil || !bytes.Equal(encoded, stateBefore) || e.lastTick != lastTick {
			t.Fatal("reading a sample changed timer state")
		}
	}
	diskAfter, err := os.ReadFile(filepath.Join(e.dir, "state.json"))
	if err != nil || !bytes.Equal(diskBefore, diskAfter) {
		t.Fatal("reading a sample changed persisted data")
	}
	*now = lastTick.Add(237 * time.Millisecond)
	paused := actionOK(t, e, ActionRequest{Action: "pause"})
	if paused.TimerSampleAgeMs != 0 || paused.State.Timer.ElapsedMs != 5237 {
		t.Fatalf("pause did not save authoritative millisecond time: %#v", paused)
	}
	*now = now.Add(500 * time.Millisecond)
	if response := e.Snapshot(); response.TimerSampleAgeMs != 0 || response.State.Timer.ElapsedMs != 5237 {
		t.Fatal("paused snapshot continued interpolating")
	}
}

func TestPausedStateSurvivesRestartExactly(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "set_subject", Subject: "MATH255"})
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 37500*time.Millisecond)
	before := actionOK(t, e, ActionRequest{Action: "pause"})
	if before.State.Timer.ElapsedMs != 37500 {
		t.Fatalf("unexpected elapsed: %d", before.State.Timer.ElapsedMs)
	}
	loaded, err := NewEngine(e.dir)
	if err != nil {
		t.Fatal(err)
	}
	after := loaded.Snapshot()
	if after.State.Timer.Running || after.State.Timer.ElapsedMs != before.State.Timer.ElapsedMs || after.State.Timer.Subject != "MATH255" || after.State.Timer.ID != before.State.Timer.ID {
		t.Fatalf("pause was not restored exactly: %#v", after.State.Timer)
	}
	if after.State.Daily["2026-12-11"] != 37500 {
		t.Fatalf("wrong daily total: %#v", after.State.Daily)
	}
}

func TestAbruptRestartUsesCheckpointAndNeverOfflineTime(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 7*time.Second)
	loaded, err := NewEngine(e.dir) // No pause or clean shutdown occurred.
	if err != nil {
		t.Fatal(err)
	}
	r := loaded.Snapshot()
	if r.State.Timer.Running || r.State.Timer.ElapsedMs != 7000 || r.Warning == "" {
		t.Fatalf("unsafe active recovery: %#v", r)
	}
}

func TestLongGapAndBackwardsClockPauseWithoutCounting(t *testing.T) {
	for _, gap := range []time.Duration{30 * time.Minute, -time.Second} {
		t.Run(gap.String(), func(t *testing.T) {
			e, now := testEngine(t)
			actionOK(t, e, ActionRequest{Action: "start"})
			advanceBy(t, e, now, 5*time.Second)
			*now = now.Add(gap)
			if err := e.Tick(*now); err != nil {
				t.Fatal(err)
			}
			r := e.Snapshot()
			if r.State.Timer.Running || r.State.Timer.ElapsedMs != 5000 || r.State.Daily["2026-12-11"] != 5000 {
				t.Fatalf("gap counted as study: %#v", r.State)
			}
		})
	}
}

func TestResetRequiresFreshTwoStepTokenAndKeepsHistory(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 8*time.Second)
	for _, req := range []ActionRequest{{Action: "reset"}, {Action: "finish"}, {Action: "reset_confirm"}, {Action: "reset_confirm", Challenge: "invented"}} {
		if _, err := e.Action(req); err == nil {
			t.Fatalf("accepted bypass: %#v", req)
		}
	}
	prepared := actionOK(t, e, ActionRequest{Action: "reset_prepare"})
	if prepared.ResetChallenge == "" || prepared.State.Timer.Running || prepared.State.Timer.ElapsedMs != 8000 {
		t.Fatalf("first confirmation reset progress: %#v", prepared)
	}
	confirmed := actionOK(t, e, ActionRequest{Action: "reset_confirm", Challenge: prepared.ResetChallenge})
	if confirmed.State.Timer.ElapsedMs != 0 || confirmed.State.Timer.Running || len(confirmed.State.History) != 1 || confirmed.State.History[0].FocusMs != 8000 || confirmed.State.Daily["2026-12-11"] != 8000 {
		t.Fatalf("reset damaged history: %#v", confirmed.State)
	}
	if _, err := e.Action(ActionRequest{Action: "reset_confirm", Challenge: prepared.ResetChallenge}); err == nil {
		t.Fatal("replayed confirmation accepted")
	}
}

func TestExpiredResetConfirmationDoesNotErase(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, time.Second)
	r := actionOK(t, e, ActionRequest{Action: "reset_prepare", Intent: "finish"})
	*now = now.Add(2*time.Minute + time.Second)
	if _, err := e.Action(ActionRequest{Action: "reset_confirm", Challenge: r.ResetChallenge}); err == nil {
		t.Fatal("expired confirmation accepted")
	}
	if e.Snapshot().State.Timer.ElapsedMs != 1000 {
		t.Fatal("expired confirmation erased progress")
	}
}

func TestModeDurationAndSubjectCannotDiscardProgress(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 2*time.Second)
	actionOK(t, e, ActionRequest{Action: "pause"})
	for _, req := range []ActionRequest{{Action: "set_mode", Mode: "stopwatch"}, {Action: "set_duration", Minutes: 15}, {Action: "set_subject", Subject: "ME221"}} {
		if _, err := e.Action(req); err == nil {
			t.Fatalf("unconfirmed change accepted: %#v", req)
		}
	}
	settings := e.Snapshot().State.Settings
	settings.CountdownMinutes = 15
	r := actionOK(t, e, ActionRequest{Action: "settings", Settings: &settings})
	if r.State.Timer.ElapsedMs != 2000 || r.State.Timer.DurationMs != 50*60000 || r.State.Timer.Mode != "countdown" {
		t.Fatalf("settings overwrote active unit: %#v", r.State.Timer)
	}
}

func TestCountdownCompletesExactlyOnce(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "set_duration", Minutes: 1})
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 65*time.Second)
	r := e.Snapshot()
	if r.State.Timer.Running || !r.State.Timer.Completed || r.State.Timer.ElapsedMs != 60000 || len(r.State.History) != 1 || r.State.Daily["2026-12-11"] != 60000 || r.EventSeq != 1 {
		t.Fatalf("bad completion: %#v", r)
	}
	if _, err := e.Action(ActionRequest{Action: "start"}); err == nil {
		t.Fatal("completed countdown restarted silently")
	}
	loaded, err := NewEngine(e.dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Snapshot().State.History) != 1 {
		t.Fatal("restart duplicated completed session")
	}
}

func TestPomodoroSequenceAndBreakAccounting(t *testing.T) {
	e, now := testEngine(t)
	settings := e.Snapshot().State.Settings
	settings.FocusMinutes, settings.ShortBreakMinutes, settings.LongBreakMinutes, settings.Rounds = 1, 1, 1, 2
	actionOK(t, e, ActionRequest{Action: "settings", Settings: &settings})
	actionOK(t, e, ActionRequest{Action: "set_mode", Mode: "pomodoro"})
	for i, phase := range []string{"focus", "short_break", "focus", "long_break"} {
		before := e.Snapshot().State.Timer
		if before.Phase != phase {
			t.Fatalf("phase %d: got %s want %s", i, before.Phase, phase)
		}
		if _, err := e.Action(ActionRequest{Action: "next"}); err == nil {
			t.Fatal("incomplete phase advanced")
		}
		actionOK(t, e, ActionRequest{Action: "start"})
		advanceBy(t, e, now, time.Minute)
		actionOK(t, e, ActionRequest{Action: "next"})
	}
	r := e.Snapshot()
	if r.State.Timer.Phase != "focus" || r.State.Timer.Round != 1 || r.State.Timer.CompletedFocus != 2 || len(r.State.History) != 2 || r.State.Daily["2026-12-11"] != 120000 {
		t.Fatalf("wrong pomodoro accounting: %#v", r.State)
	}
}

func TestPomodoroAutomaticTransitionsRemainConsistent(t *testing.T) {
	e, now := testEngine(t)
	settings := e.Snapshot().State.Settings
	settings.FocusMinutes, settings.ShortBreakMinutes, settings.LongBreakMinutes, settings.Rounds = 1, 1, 1, 2
	settings.AutoStartBreaks, settings.AutoStartFocus = true, true
	actionOK(t, e, ActionRequest{Action: "settings", Settings: &settings})
	actionOK(t, e, ActionRequest{Action: "set_mode", Mode: "pomodoro"})
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 2*time.Minute)
	r := e.Snapshot()
	if !r.State.Timer.Running || r.State.Timer.Phase != "focus" || r.State.Timer.Round != 2 || r.State.Timer.ElapsedMs != 0 || r.State.Timer.CompletedFocus != 1 || len(r.State.History) != 1 || r.State.Daily["2026-12-11"] != 60000 || r.EventSeq != 2 {
		t.Fatalf("bad automatic transition: %#v", r)
	}
}

func TestCorruptPrimaryUsesValidBackup(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 3*time.Second)
	actionOK(t, e, ActionRequest{Action: "pause"})
	if err := os.WriteFile(filepath.Join(e.dir, "state.json"), []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err := NewEngine(e.dir)
	if err != nil {
		t.Fatal(err)
	}
	r := loaded.Snapshot()
	if r.State.Timer.ElapsedMs != 3000 || r.State.Timer.Running || !strings.Contains(r.Warning, "Sicherung") {
		t.Fatalf("backup not recovered: %#v", r)
	}
	if _, err := readDisk(filepath.Join(e.dir, "state.json")); err != nil {
		t.Fatalf("primary not repaired: %v", err)
	}
}

func TestBothCorruptFilesFailClosedWithoutOverwrite(t *testing.T) {
	e, _ := testEngine(t)
	bad := []byte("not valid data")
	for _, name := range []string{"state.json", "state.backup.json"} {
		if err := os.WriteFile(filepath.Join(e.dir, name), bad, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := NewEngine(e.dir); err == nil {
		t.Fatal("corrupt data silently reset")
	}
	for _, name := range []string{"state.json", "state.backup.json"} {
		b, err := os.ReadFile(filepath.Join(e.dir, name))
		if err != nil || string(b) != string(bad) {
			t.Fatalf("corrupt source overwritten: %s", name)
		}
	}
}

func TestSaveFailurePausesAndNeverClaimsSuccess(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 2*time.Second)
	before := e.Snapshot()
	oldDir := e.dir
	e.dir = filepath.Join(oldDir, "missing", "directory")
	*now = now.Add(time.Second)
	r, err := e.Action(ActionRequest{Action: "pause"})
	if err == nil || r.SaveError == "" || r.State.Timer.Running || r.SavedAt != before.SavedAt || r.State.Timer.ElapsedMs != 3000 {
		t.Fatalf("false save success: %#v, %v", r, err)
	}
	e.dir = oldDir
	r = actionOK(t, e, ActionRequest{Action: "pause"})
	if r.SaveError != "" {
		t.Fatal("save error did not clear after recovery")
	}
	loaded, err := NewEngine(oldDir)
	if err != nil || loaded.Snapshot().State.Timer.ElapsedMs != 3000 {
		t.Fatalf("failed to save recovered state: %v", err)
	}
}

func TestBackupFailureReportsDegradedButKeepsPrimary(t *testing.T) {
	e, _ := testEngine(t)
	backup := filepath.Join(e.dir, "state.backup.json")
	if err := os.Remove(backup); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(backup, 0700); err != nil {
		t.Fatal(err)
	}
	r := actionOK(t, e, ActionRequest{Action: "notes", Notes: "Stored despite backup failure"})
	if r.SaveError != "" || r.Warning == "" {
		t.Fatalf("backup failure status wrong: %#v", r)
	}
	s, err := readDisk(filepath.Join(e.dir, "state.json"))
	if err != nil || s.Notes != r.State.Notes {
		t.Fatalf("primary not committed: %#v %v", s, err)
	}
}

func TestStudyTimeSplitAtLocalMidnight(t *testing.T) {
	e, now := testEngine(t)
	*now = time.Date(2026, 12, 11, 23, 59, 58, 0, now.Location())
	e.lastTick, e.lastSave = *now, *now
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 4*time.Second)
	r := e.Snapshot()
	if r.State.Daily["2026-12-11"] != 2000 || r.State.Daily["2026-12-12"] != 2000 {
		t.Fatalf("wrong midnight allocation: %#v", r.State.Daily)
	}
}

func TestImportNeedsConfirmationAndKeepsRecoveryCopy(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "notes", Notes: "Previous notes"})
	backup := defaultState()
	backup.Notes = "Imported notes"
	backup.Timer.ElapsedMs = 12345
	backup.Timer.Running = true
	backup.Timer.StartedAt = stamp(now.Add(-12345 * time.Millisecond))
	backup.Daily["2026-12-10"] = 12345
	prepared := actionOK(t, e, ActionRequest{Action: "import_prepare", Backup: &backup})
	if prepared.ImportChallenge == "" || prepared.State.Notes != "Previous notes" {
		t.Fatal("import applied before second confirmation")
	}
	r := actionOK(t, e, ActionRequest{Action: "import_confirm", Challenge: prepared.ImportChallenge})
	if r.State.Timer.Running || r.State.Timer.ElapsedMs != 12345 || r.State.Notes != "Imported notes" {
		t.Fatalf("bad restore: %#v", r.State)
	}
	if _, err := os.Stat(filepath.Join(e.dir, "before-import-"+now.Format("20060102-150405")+".json")); err != nil {
		t.Fatalf("recovery copy missing: %v", err)
	}
	if _, err := e.Action(ActionRequest{Action: "import_confirm", Challenge: prepared.ImportChallenge}); err == nil {
		t.Fatal("replayed import accepted")
	}
}

func TestSnapshotDoesNotAliasMutableState(t *testing.T) {
	e, _ := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "task_add", Title: "Original"})
	r := e.Snapshot()
	r.State.Tasks[0].Title = "Changed"
	r.State.Daily["2026-12-10"] = 999
	r.State.Subjects[0] = "Changed"
	actual := e.Snapshot().State
	if actual.Tasks[0].Title != "Original" || actual.Daily["2026-12-10"] != 0 || actual.Subjects[0] != "Study" {
		t.Fatal("response aliases engine state")
	}
}

func TestResetConfirmationCannotTargetResumedUnit(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 3*time.Second)
	prepared := actionOK(t, e, ActionRequest{Action: "reset_prepare"})
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, time.Second)
	if _, err := e.Action(ActionRequest{Action: "reset_confirm", Challenge: prepared.ResetChallenge}); err == nil {
		t.Fatal("stale reset erased a resumed unit")
	}
	if e.Snapshot().State.Timer.ElapsedMs != 4000 {
		t.Fatal("resumed progress changed")
	}
}

func TestImportConfirmationExpiresOnSubsequentEditsOrStart(t *testing.T) {
	for _, request := range []ActionRequest{{Action: "notes", Notes: "A newer edit"}, {Action: "start"}} {
		t.Run(request.Action, func(t *testing.T) {
			e, _ := testEngine(t)
			originalID := e.Snapshot().State.Timer.ID
			backup := defaultState()
			backup.Notes = "Older imported note"
			prepared := actionOK(t, e, ActionRequest{Action: "import_prepare", Backup: &backup})
			actionOK(t, e, request)
			if _, err := e.Action(ActionRequest{Action: "import_confirm", Challenge: prepared.ImportChallenge}); err == nil {
				t.Fatal("stale import confirmation overwritten a later action")
			}
			current := e.Snapshot().State
			if current.Timer.ID != originalID || current.Notes == backup.Notes {
				t.Fatal("stale import mutated current state")
			}
		})
	}
}

func TestInvalidBackupStatesFailBeforeImport(t *testing.T) {
	validHistory := func() Session {
		return Session{ID: randomID(), Subject: "Lernen", Mode: "countdown", StartedAt: "2026-12-11T12:00:00+03:00", EndedAt: "2026-12-11T12:01:00+03:00", FocusMs: 60000, Status: "completed"}
	}
	for _, tc := range []struct {
		name   string
		change func(*State)
	}{
		{"wrong-version", func(s *State) { s.Version++ }},
		{"unknown-mode", func(s *State) { s.Timer.Mode = "unknown" }},
		{"negative-elapsed", func(s *State) { s.Timer.ElapsedMs = -1 }},
		{"missing-id", func(s *State) { s.Timer.ID = "" }},
		{"bad-rounds", func(s *State) { s.Settings.Rounds = 1 }},
		{"completed-stopwatch", func(s *State) { s.Timer.Mode = "stopwatch"; s.Timer.DurationMs = 0; s.Timer.Completed = true }},
		{"running-completed", func(s *State) {
			s.Timer.ElapsedMs = s.Timer.DurationMs
			s.Timer.Completed = true
			s.Timer.Running = true
		}},
		{"archived-incomplete", func(s *State) { s.Timer.Archived = true }},
		{"elapsed-without-start", func(s *State) { s.Timer.ElapsedMs = 1000; s.Timer.StartedAt = "" }},
		{"invalid-start", func(s *State) { s.Timer.StartedAt = "=1+1" }},
		{"invalid-history-date", func(s *State) { h := validHistory(); h.StartedAt = "=1+1"; s.History = []Session{h} }},
		{"duplicate-history-id", func(s *State) { h := validHistory(); s.History = []Session{h, h} }},
		{"invalid-history-status", func(s *State) { h := validHistory(); h.Status = "unknown"; s.History = []Session{h} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, _ := testEngine(t)
			originalID := e.Snapshot().State.Timer.ID
			invalid := defaultState()
			tc.change(&invalid)
			r, err := e.Action(ActionRequest{Action: "import_prepare", Backup: &invalid})
			if err == nil || r.ImportChallenge != "" {
				t.Fatal("invalid backup was accepted")
			}
			if r.State.Timer.ID != originalID {
				t.Fatal("invalid backup replaced current state")
			}
		})
	}
}

func TestTimerRetainsFractionalMillisecondsAcrossTicks(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "set_mode", Mode: "stopwatch"})
	actionOK(t, e, ActionRequest{Action: "start"})
	for i := 0; i < 40; i++ {
		*now = now.Add(250*time.Millisecond + 500*time.Microsecond)
		if err := e.Tick(*now); err != nil {
			t.Fatal(err)
		}
	}
	if got := e.Snapshot().State.Timer.ElapsedMs; got != 10020 {
		t.Fatalf("fractional tick loss: got %dms, want 10020ms", got)
	}
}

func TestLanguageChangePreservesTimerAndPersists(t *testing.T) {
	e, now := testEngine(t)
	initial := e.Snapshot().State.Timer
	for _, lang := range []string{"tr", "de", "fr", "es", "it", "en"} {
		settings := e.Snapshot().State.Settings
		settings.Language = lang
		response := actionOK(t, e, ActionRequest{Action: "settings", Settings: &settings})
		if response.State.Settings.Language != lang || response.State.Timer != initial {
			t.Fatalf("language %s unexpectedly altered pristine timer: before=%+v after=%+v", lang, initial, response.State.Timer)
		}
	}
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 3700*time.Millisecond)
	actionOK(t, e, ActionRequest{Action: "pause"})
	paused := e.Snapshot().State.Timer
	settings := e.Snapshot().State.Settings
	settings.Language = "tr"
	updated := actionOK(t, e, ActionRequest{Action: "settings", Settings: &settings})
	if updated.State.Timer != paused {
		t.Fatalf("switching language altered paused timer: before=%+v after=%+v", paused, updated.State.Timer)
	}
	restarted, err := NewEngine(e.dir)
	if err != nil {
		t.Fatal(err)
	}
	if restarted.Snapshot().State.Settings.Language != "tr" || restarted.Snapshot().State.Timer != paused {
		t.Fatal("language or timer wasn't preserved after restart")
	}
}

func TestChangingModeRequiresTwoConfirmationsAndPreservesStudyHistory(t *testing.T) {
	e, now := testEngine(t)
	actionOK(t, e, ActionRequest{Action: "task_add", Title: "WebWork", Note: "Keep this"})
	actionOK(t, e, ActionRequest{Action: "notes", Notes: "Important study notes"})
	actionOK(t, e, ActionRequest{Action: "start"})
	advanceBy(t, e, now, 1300*time.Millisecond)
	actionOK(t, e, ActionRequest{Action: "pause"})
	initial := e.Snapshot().State
	if _, err := e.Action(ActionRequest{Action: "set_mode", Mode: "pomodoro"}); err == nil {
		t.Fatal("unconfirmed mode change erased protected timer")
	}
	for _, invalid := range []ActionRequest{
		{Action: "reset_prepare", Intent: "switch_mode", Mode: "countdown"},
		{Action: "reset_prepare", Intent: "switch_mode", Mode: "garbage"},
	} {
		if _, err := e.Action(invalid); err == nil {
			t.Fatalf("invalid mode switch accepted: %#v", invalid)
		}
	}
	prepared := actionOK(t, e, ActionRequest{Action: "reset_prepare", Intent: "switch_mode", Mode: "pomodoro"})
	if prepared.ResetChallenge == "" || prepared.State.Timer.Mode != "countdown" || prepared.State.Timer.ElapsedMs != initial.Timer.ElapsedMs || len(prepared.State.History) != len(initial.History) {
		t.Fatalf("first confirmation changed timer: %#v", prepared)
	}
	if _, err := e.Action(ActionRequest{Action: "reset_confirm", Challenge: "wrong"}); err == nil {
		t.Fatal("forged confirmation accepted")
	}
	switched := actionOK(t, e, ActionRequest{Action: "reset_confirm", Challenge: prepared.ResetChallenge})
	if switched.State.Timer.Mode != "pomodoro" || switched.State.Timer.ElapsedMs != 0 || switched.State.Timer.Running || len(switched.State.History) != 1 || switched.State.History[0].FocusMs != initial.Timer.ElapsedMs || switched.State.Notes != initial.Notes || len(switched.State.Tasks) != 1 || switched.State.Daily["2026-12-11"] != initial.Timer.ElapsedMs {
		t.Fatalf("switch discarded study data or picked wrong mode: %#v", switched.State)
	}
	if _, err := e.Action(ActionRequest{Action: "reset_confirm", Challenge: prepared.ResetChallenge}); err == nil {
		t.Fatal("replayed switch confirmation accepted")
	}
	restored, err := NewEngine(e.dir)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Snapshot().State.Timer.Mode != "pomodoro" || restored.Snapshot().State.Notes != "Important study notes" {
		t.Fatal("restart discarded safely switched state")
	}
}
