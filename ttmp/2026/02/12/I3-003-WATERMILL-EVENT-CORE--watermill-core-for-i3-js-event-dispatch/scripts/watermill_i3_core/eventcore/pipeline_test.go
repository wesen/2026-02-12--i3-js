package eventcore

import (
	"context"
	"testing"
	"time"
)

func TestTopicBridgeForwardsToDispatcher(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	bus := NewGoChannelBus()
	defer func() { _ = bus.Close() }()

	registry := NewCallbackRegistry()
	dispatcher := NewSerialDispatcher(registry, DispatcherOptions{QueueSize: 16})
	dispatcher.Start(ctx)
	defer dispatcher.Close()

	bridge := NewTopicBridge(bus, dispatcher)
	defer func() { _ = bridge.Close() }()

	if err := bridge.AttachTopic(ctx, "i3.window.focus"); err != nil {
		t.Fatalf("attach topic failed: %v", err)
	}

	done := make(chan struct{})
	_, err := registry.Add("i3.window.focus", func(_ context.Context, event I3Event) {
		if got := event.Payload["name"]; got != "Terminal" {
			t.Fatalf("unexpected payload value: %#v", got)
		}
		close(done)
	})
	if err != nil {
		t.Fatalf("register callback failed: %v", err)
	}

	if err := bus.Publish(ctx, I3Event{
		Topic:   "i3.window.focus",
		Payload: map[string]any{"name": "Terminal"},
	}); err != nil {
		t.Fatalf("publish failed: %v", err)
	}

	select {
	case <-done:
	case <-ctx.Done():
		t.Fatalf("timed out waiting for callback")
	}
}

