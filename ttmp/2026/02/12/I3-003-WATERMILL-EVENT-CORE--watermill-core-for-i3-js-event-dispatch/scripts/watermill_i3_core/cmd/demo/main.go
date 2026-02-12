package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"i3-watermill-core/eventcore"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	bus := eventcore.NewGoChannelBus()
	defer func() { _ = bus.Close() }()

	registry := eventcore.NewCallbackRegistry()
	dispatcher := eventcore.NewSerialDispatcher(registry, eventcore.DispatcherOptions{QueueSize: 64})
	dispatcher.Start(ctx)
	defer dispatcher.Close()

	bridge := eventcore.NewTopicBridge(bus, dispatcher)
	defer func() { _ = bridge.Close() }()

	if err := bridge.AttachTopic(ctx, "i3.window.focus"); err != nil {
		panic(err)
	}
	if err := bridge.AttachTopic(ctx, "i3.workspace.focus"); err != nil {
		panic(err)
	}

	var mu sync.Mutex
	order := make([]string, 0, 4)
	done := make(chan struct{})
	var handled int

	register := func(topic string) {
		_, err := registry.Add(topic, func(_ context.Context, event eventcore.I3Event) {
			mu.Lock()
			defer mu.Unlock()
			order = append(order, fmt.Sprintf("%s:%v", event.Topic, event.Payload["name"]))
			handled++
			if handled == 4 {
				close(done)
			}
		})
		if err != nil {
			panic(err)
		}
	}

	register("i3.window.focus")
	register("i3.workspace.focus")

	events := []eventcore.I3Event{
		{Topic: "i3.window.focus", Payload: map[string]any{"name": "Terminal"}},
		{Topic: "i3.workspace.focus", Payload: map[string]any{"name": "2"}},
		{Topic: "i3.window.focus", Payload: map[string]any{"name": "Browser"}},
		{Topic: "i3.workspace.focus", Payload: map[string]any{"name": "3"}},
	}

	for _, event := range events {
		if err := bus.Publish(ctx, event); err != nil {
			panic(err)
		}
	}

	select {
	case <-done:
	case <-ctx.Done():
		panic("timed out waiting for dispatched events")
	}

	mu.Lock()
	fmt.Println("dispatched order (may interleave across topics):")
	for i, item := range order {
		fmt.Printf("%d. %s\n", i+1, item)
	}
	mu.Unlock()

	fmt.Println("demo complete")
}
