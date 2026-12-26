package events

import (
	"testing"
)

type recordedEvent struct {
	name string
	data []any
}

type mockEmitter struct {
	events []recordedEvent
}

func (m *mockEmitter) Emit(name string, data ...any) bool {
	m.events = append(m.events, recordedEvent{name: name, data: data})
	return true
}

func TestNotifyHelpers(t *testing.T) {
	mock := &mockEmitter{}
	n := NewNotifier(mock)

	if !n.Info("Heads up", "Sync started") {
		t.Fatal("Info returned false")
	}
	if !n.Success("Done", "All saved") {
		t.Fatal("Success returned false")
	}
	if !n.Warning("Slow", "Disk space low") {
		t.Fatal("Warning returned false")
	}
	if !n.Error("Failed", "Network timeout") {
		t.Fatal("Error returned false")
	}

	if len(mock.events) != 4 {
		t.Fatalf("got %d events, want 4", len(mock.events))
	}

	wantLevels := []NotifyLevel{LevelInfo, LevelSuccess, LevelWarning, LevelError}
	for i, want := range wantLevels {
		ev := mock.events[i]
		if ev.name != EventNotify {
			t.Errorf("event[%d].name = %q, want %q", i, ev.name, EventNotify)
		}
		payload, ok := ev.data[0].(NotifyPayload)
		if !ok {
			t.Fatalf("event[%d].data[0] is %T, want NotifyPayload", i, ev.data[0])
		}
		if payload.Level != want {
			t.Errorf("event[%d].Level = %q, want %q", i, payload.Level, want)
		}
		if payload.Timestamp.IsZero() {
			t.Errorf("event[%d].Timestamp is zero", i)
		}
	}
}

func TestNotifyProgressAutoComputesPercent(t *testing.T) {
	mock := &mockEmitter{}

	if !NotifyProgress(mock, ProgressPayload{
		ID:      "import-1",
		Label:   "Importing notes",
		Current: 25,
		Total:   100,
	}) {
		t.Fatal("NotifyProgress returned false")
	}

	if len(mock.events) != 1 {
		t.Fatalf("got %d events, want 1", len(mock.events))
	}
	if mock.events[0].name != EventProgress {
		t.Fatalf("name = %q, want %q", mock.events[0].name, EventProgress)
	}
	p, ok := mock.events[0].data[0].(ProgressPayload)
	if !ok {
		t.Fatalf("data[0] is %T, want ProgressPayload", mock.events[0].data[0])
	}
	if p.Percent != 25 {
		t.Errorf("Percent = %v, want 25", p.Percent)
	}
}

func TestNilEmitterWithoutAppReturnsFalse(t *testing.T) {
	if NotifyInfo(nil, "Title", "Msg") {
		t.Error("expected false when no emitter and no active Wails app")
	}
	if NotifyProgress(nil, ProgressPayload{ID: "job"}) {
		t.Error("expected false when no emitter and no active Wails app")
	}
}
