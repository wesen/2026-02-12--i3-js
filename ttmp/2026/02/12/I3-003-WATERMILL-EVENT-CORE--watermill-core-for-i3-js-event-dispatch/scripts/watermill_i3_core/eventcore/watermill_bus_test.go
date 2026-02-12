package eventcore

import (
	"context"
	"testing"
	"time"
)

func TestGoChannelBusPublishSubscribe(t *testing.T) {
	bus := NewGoChannelBus()
	defer func() {
		_ = bus.Close()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	received := make(chan I3Event, 1)
	sub, err := bus.Subscribe(ctx, "i3.window.focus", func(_ context.Context, event I3Event) error {
		received <- event
		return nil
	})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}
	defer func() {
		_ = sub.Close()
	}()

	if err := bus.Publish(ctx, I3Event{
		Topic:   "i3.window.focus",
		Payload: map[string]any{"id": 123.0, "name": "Terminal"},
	}); err != nil {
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
		if got, ok := event.Payload["name"].(string); !ok || got != "Terminal" {
			t.Fatalf("unexpected payload name: %#v", event.Payload["name"])
		}
	case <-ctx.Done():
		t.Fatalf("timed out waiting for event")
	}
}

func TestGoChannelBusTopicIsolation(t *testing.T) {
	bus := NewGoChannelBus()
	defer func() {
		_ = bus.Close()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	received := make(chan I3Event, 1)
	sub, err := bus.Subscribe(ctx, "i3.workspace.focus", func(_ context.Context, event I3Event) error {
		received <- event
		return nil
	})
	if err != nil {
		t.Fatalf("subscribe failed: %v", err)
	}
	defer func() {
		_ = sub.Close()
	}()

	if err := bus.Publish(ctx, I3Event{Topic: "i3.window.new", Payload: map[string]any{"id": 1.0}}); err != nil {
		t.Fatalf("publish failed: %v", err)
	}

	select {
	case event := <-received:
		t.Fatalf("unexpected event delivered on wrong topic: %#v", event)
	case <-time.After(250 * time.Millisecond):
		// expected
	}

	if err := bus.Publish(ctx, I3Event{Topic: "i3.workspace.focus", Payload: map[string]any{"name": "2"}}); err != nil {
		t.Fatalf("publish failed: %v", err)
	}

	select {
	case event := <-received:
		if event.Topic != "i3.workspace.focus" {
			t.Fatalf("unexpected topic: %s", event.Topic)
		}
	case <-ctx.Done():
		t.Fatalf("timed out waiting for expected topic event")
	}
}
