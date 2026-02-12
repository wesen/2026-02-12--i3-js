package eventcore

import (
	"context"
	"testing"
	"time"
)

func TestGoChannelBusPublishSubscribe(t *testing.T) {
	bus := NewGoChannelBus()
	defer func() { _ = bus.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	received := make(chan Event, 1)
	sub, err := bus.Subscribe(ctx, "i3.window.focus", func(_ context.Context, event Event) error {
		received <- event
		return nil
	})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}
	defer func() { _ = sub.Close() }()

	if err := bus.Publish(ctx, Event{Topic: "i3.window.focus", Payload: map[string]any{"name": "Terminal"}}); err != nil {
		t.Fatalf("publish failed: %v", err)
	}

	select {
	case event := <-received:
		if event.Topic != "i3.window.focus" {
			t.Fatalf("unexpected topic: %s", event.Topic)
		}
		if event.Timestamp.IsZero() {
			t.Fatalf("timestamp should be set")
		}
	case <-ctx.Done():
		t.Fatalf("timed out waiting for event")
	}
}

func TestGoChannelBusTopicIsolation(t *testing.T) {
	bus := NewGoChannelBus()
	defer func() { _ = bus.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	received := make(chan Event, 1)
	sub, err := bus.Subscribe(ctx, "i3.workspace.focus", func(_ context.Context, event Event) error {
		received <- event
		return nil
	})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}
	defer func() { _ = sub.Close() }()

	if err := bus.Publish(ctx, Event{Topic: "i3.window.new", Payload: map[string]any{"id": 1.0}}); err != nil {
		t.Fatalf("publish failed: %v", err)
	}
	select {
	case e := <-received:
		t.Fatalf("unexpected event on wrong topic: %#v", e)
	case <-time.After(200 * time.Millisecond):
	}
}
