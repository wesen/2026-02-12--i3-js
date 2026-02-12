package gojamodule

import (
	"context"
	"testing"
	"time"

	"github.com/dop251/goja"
	"i3-goja-lib/eventcore"
	"i3-goja-lib/i3client"
	runtime2 "i3-goja-lib/runtime"
)

func setupModule(t *testing.T) (*goja.Runtime, *runtime2.Service, *i3client.FakeConnector, func()) {
	t.Helper()
	vm := goja.New()
	fake := i3client.NewFakeConnector()
	fake.CommandResult = []map[string]any{{"success": true}}
	fake.VersionResult = map[string]any{"major": float64(4), "minor": float64(24)}
	fake.WorkspacesResult = []map[string]any{{"name": "1"}}

	bus := eventcore.NewGoChannelBus()
	svc := runtime2.NewService(fake, bus, runtime2.Options{QueueSize: 64})
	if _, err := Install(vm, svc); err != nil {
		t.Fatalf("install failed: %v", err)
	}

	cleanup := func() {
		_ = svc.StopEvents()
		_ = bus.Close()
	}
	return vm, svc, fake, cleanup
}

func TestInstallAndQueryAPI(t *testing.T) {
	vm, _, _, cleanup := setupModule(t)
	defer cleanup()

	if _, err := vm.RunString(`
		const version = i3.getVersion();
		if (version.major !== 4) { throw new Error("bad version"); }
		const workspaces = i3.getWorkspaces();
		if (workspaces.length !== 1) { throw new Error("bad workspace length"); }
		const cmd = i3.command("workspace 1");
		if (cmd.length !== 1 || cmd[0].success !== true) { throw new Error("bad command result"); }
	`); err != nil {
		t.Fatalf("js query script failed: %v", err)
	}
}

func TestEventLifecycleAPI(t *testing.T) {
	vm, svc, fake, cleanup := setupModule(t)
	defer cleanup()

	if _, err := vm.RunString(`
		globalThis.received = [];
		globalThis.unsub = i3.on("i3.workspace.focus", function(event) {
			received.push(event.payload.name);
		});
		i3.startEvents(["workspace"]);
	`); err != nil {
		t.Fatalf("js setup script failed: %v", err)
	}

	if err := fake.Emit(context.Background(), "i3.workspace.focus", map[string]any{"name": "2"}); err != nil {
		t.Fatalf("emit failed: %v", err)
	}

	drained := 0
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		v, err := vm.RunString(`i3.poll(10)`)
		if err != nil {
			t.Fatalf("poll call failed: %v", err)
		}
		drained = int(v.ToInteger())
		if drained > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if drained != 1 {
		t.Fatalf("expected one drained event, got %d", drained)
	}

	if _, err := vm.RunString(`
		if (received.length !== 1 || received[0] !== "2") { throw new Error("callback payload mismatch"); }
		unsub();
		i3.stopEvents();
	`); err != nil {
		t.Fatalf("js verification script failed: %v", err)
	}

	if err := fake.Emit(context.Background(), "i3.workspace.focus", map[string]any{"name": "3"}); err == nil {
		t.Fatalf("expected emit error after stop")
	}

	if drained := svc.Poll(10); drained != 0 {
		t.Fatalf("expected no drained events after stop, got %d", drained)
	}
}
