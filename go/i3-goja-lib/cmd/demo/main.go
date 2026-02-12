package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/dop251/goja"
	"i3-goja-lib/eventcore"
	"i3-goja-lib/gojamodule"
	"i3-goja-lib/i3client"
	runtime2 "i3-goja-lib/runtime"
)

func main() {
	ctx := context.Background()
	fake := i3client.NewFakeConnector()
	fake.CommandResult = []map[string]any{{"success": true}}
	fake.VersionResult = map[string]any{"major": float64(4), "minor": float64(24), "human_readable": "4.24"}
	fake.WorkspacesResult = []map[string]any{{"name": "1", "focused": true}, {"name": "2", "focused": false}}

	bus := eventcore.NewGoChannelBus()
	defer func() { _ = bus.Close() }()

	svc := runtime2.NewService(fake, bus, runtime2.Options{QueueSize: 64})
	defer func() { _ = svc.StopEvents() }()

	vm := goja.New()
	if _, err := gojamodule.Install(vm, svc); err != nil {
		log.Fatalf("install module: %v", err)
	}

	script := `
		const seen = [];
		i3.on("i3.workspace.focus", function(event) {
			seen.push(event.payload.name);
		});
		const version = i3.getVersion();
		const workspaces = i3.getWorkspaces();
		i3.startEvents(["workspace"]);
		globalThis.demoState = {version, workspaces, seen};
	`
	if _, err := vm.RunString(script); err != nil {
		log.Fatalf("run setup script: %v", err)
	}

	if err := fake.Emit(ctx, "i3.workspace.focus", map[string]any{"name": "2"}); err != nil {
		log.Fatalf("emit event: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		v, err := vm.RunString(`i3.poll(10)`)
		if err != nil {
			log.Fatalf("poll events: %v", err)
		}
		if int(v.ToInteger()) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	state := vm.Get("demoState").Export()
	fmt.Printf("demo ok: %#v\n", state)
}
