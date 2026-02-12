package i3client

import (
	"context"
	"errors"
	"testing"

	i3 "go.i3wm.org/i3/v4"
)

func TestFakeConnectorEmit(t *testing.T) {
	fake := NewFakeConnector()
	ctx := context.Background()

	called := false
	sub, err := fake.Subscribe(ctx, []string{"workspace"}, func(_ context.Context, event Event) error {
		called = true
		if event.Topic != "i3.workspace.focus" {
			t.Fatalf("unexpected topic: %s", event.Topic)
		}
		if got := event.Payload["name"]; got != "1" {
			t.Fatalf("unexpected payload name: %#v", got)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}

	if err := fake.Emit(ctx, "i3.workspace.focus", map[string]any{"name": "1"}); err != nil {
		t.Fatalf("emit failed: %v", err)
	}
	if !called {
		t.Fatalf("expected callback to be called")
	}

	if err := sub.Close(); err != nil {
		t.Fatalf("close failed: %v", err)
	}
	if err := fake.Emit(ctx, "i3.workspace.focus", map[string]any{"name": "2"}); err == nil {
		t.Fatalf("expected emit failure after close")
	}
}

func TestFakeConnectorSubscribeError(t *testing.T) {
	fake := NewFakeConnector()
	fake.SubscribeErr = errors.New("boom")

	_, err := fake.Subscribe(context.Background(), []string{"workspace"}, func(_ context.Context, _ Event) error {
		return nil
	})
	if err == nil || err.Error() != "boom" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNormalizeEvent(t *testing.T) {
	topic, payload, err := normalizeEvent(i3.WorkspaceEvent{Change: "focus"})
	if err != nil {
		t.Fatalf("normalize failed: %v", err)
	}
	if topic != "i3.workspace.focus" {
		t.Fatalf("unexpected topic: %s", topic)
	}
	if got := payload["change"]; got != "focus" {
		t.Fatalf("unexpected payload change: %#v", got)
	}
}
