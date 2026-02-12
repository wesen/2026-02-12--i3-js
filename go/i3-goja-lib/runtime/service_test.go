package runtime

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"i3-goja-lib/eventcore"
	"i3-goja-lib/i3client"
)

func TestServiceEventFlowAndPoll(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	fake := i3client.NewFakeConnector()
	fake.VersionResult = map[string]any{"major": float64(4), "minor": float64(24)}
	fake.WorkspacesResult = []map[string]any{{"name": "1"}, {"name": "2"}}
	fake.CommandResult = []map[string]any{{"success": true}}

	bus := eventcore.NewGoChannelBus()
	defer func() { _ = bus.Close() }()

	svc := NewService(fake, bus, Options{QueueSize: 32})

	var count int32
	unsub, err := svc.On("i3.workspace.focus", func(event eventcore.Event) {
		if got := event.Payload["name"]; got != "1" {
			t.Fatalf("unexpected payload name: %#v", got)
		}
		atomic.AddInt32(&count, 1)
	})
	if err != nil {
		t.Fatalf("register hook failed: %v", err)
	}
	defer unsub()

	if err := svc.StartEvents(ctx, []string{"workspace"}); err != nil {
		t.Fatalf("start events failed: %v", err)
	}

	if err := fake.Emit(ctx, "i3.workspace.focus", map[string]any{"name": "1"}); err != nil {
		t.Fatalf("emit failed: %v", err)
	}

	deadline := time.After(2 * time.Second)
	for atomic.LoadInt32(&count) == 0 {
		svc.Poll(16)
		select {
		case <-deadline:
			t.Fatalf("timed out waiting for callback")
		default:
			time.Sleep(10 * time.Millisecond)
		}
	}

	version, err := svc.GetVersion(ctx)
	if err != nil {
		t.Fatalf("get version failed: %v", err)
	}
	if got := version["major"]; got != float64(4) {
		t.Fatalf("unexpected major version: %#v", got)
	}

	workspaces, err := svc.GetWorkspaces(ctx)
	if err != nil {
		t.Fatalf("get workspaces failed: %v", err)
	}
	if len(workspaces) != 2 {
		t.Fatalf("unexpected workspace count: %d", len(workspaces))
	}

	results, err := svc.Command(ctx, "workspace 1")
	if err != nil {
		t.Fatalf("command failed: %v", err)
	}
	if len(results) != 1 || results[0]["success"] != true {
		t.Fatalf("unexpected command result: %#v", results)
	}

	if err := svc.StopEvents(); err != nil {
		t.Fatalf("stop events failed: %v", err)
	}
	if err := fake.Emit(ctx, "i3.workspace.focus", map[string]any{"name": "1"}); err == nil {
		t.Fatalf("expected emit to fail after stop")
	}
}

func TestServiceStartEventsErrors(t *testing.T) {
	ctx := context.Background()
	fake := i3client.NewFakeConnector()
	fake.SubscribeErr = errors.New("subscribe boom")
	bus := eventcore.NewGoChannelBus()
	defer func() { _ = bus.Close() }()

	svc := NewService(fake, bus, Options{})
	if err := svc.StartEvents(ctx, []string{"workspace"}); err == nil {
		t.Fatalf("expected subscribe error")
	}
}

func TestServiceDoubleStart(t *testing.T) {
	ctx := context.Background()
	fake := i3client.NewFakeConnector()
	bus := eventcore.NewGoChannelBus()
	defer func() { _ = bus.Close() }()

	svc := NewService(fake, bus, Options{})
	if err := svc.StartEvents(ctx, []string{"workspace"}); err != nil {
		t.Fatalf("start events failed: %v", err)
	}
	if err := svc.StartEvents(ctx, []string{"workspace"}); err == nil {
		t.Fatalf("expected double-start error")
	}
	if err := svc.StopEvents(); err != nil {
		t.Fatalf("stop events failed: %v", err)
	}
}
