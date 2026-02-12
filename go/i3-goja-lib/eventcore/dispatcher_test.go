package eventcore

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSerialDispatcherPreservesOrder(t *testing.T) {
	registry := NewCallbackRegistry()
	dispatcher := NewSerialDispatcher(registry, DispatcherOptions{QueueSize: 64})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	dispatcher.Start(ctx)
	defer dispatcher.Close()

	received := make([]int, 0, 6)
	var mu sync.Mutex
	done := make(chan struct{})

	_, err := registry.Add("i3.window.focus", func(event Event) {
		mu.Lock()
		defer mu.Unlock()
		received = append(received, int(event.Payload["seq"].(float64)))
		if len(received) == 6 {
			close(done)
		}
	})
	if err != nil {
		t.Fatalf("add callback failed: %v", err)
	}

	for i := 1; i <= 6; i++ {
		if err := dispatcher.Enqueue(Event{Topic: "i3.window.focus", Payload: map[string]any{"seq": float64(i)}}); err != nil {
			t.Fatalf("enqueue failed: %v", err)
		}
	}

	select {
	case <-done:
	case <-ctx.Done():
		t.Fatalf("timed out waiting for callbacks")
	}

	expected := []int{1, 2, 3, 4, 5, 6}
	mu.Lock()
	defer mu.Unlock()
	for i := range expected {
		if received[i] != expected[i] {
			t.Fatalf("order mismatch at %d: got %d want %d", i, received[i], expected[i])
		}
	}
}

func TestSerialDispatcherNoConcurrentCallbacks(t *testing.T) {
	registry := NewCallbackRegistry()
	dispatcher := NewSerialDispatcher(registry, DispatcherOptions{QueueSize: 256})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dispatcher.Start(ctx)
	defer dispatcher.Close()

	var active int32
	var maxActive int32
	var handled int32
	const total = 40
	done := make(chan struct{})

	_, err := registry.Add("i3.window.new", func(_ Event) {
		cur := atomic.AddInt32(&active, 1)
		for {
			prev := atomic.LoadInt32(&maxActive)
			if cur <= prev || atomic.CompareAndSwapInt32(&maxActive, prev, cur) {
				break
			}
		}
		time.Sleep(2 * time.Millisecond)
		atomic.AddInt32(&active, -1)
		if atomic.AddInt32(&handled, 1) == total {
			close(done)
		}
	})
	if err != nil {
		t.Fatalf("add callback failed: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_ = dispatcher.Enqueue(Event{Topic: "i3.window.new", Payload: map[string]any{"idx": float64(idx)}})
		}(i)
	}
	wg.Wait()

	select {
	case <-done:
	case <-ctx.Done():
		t.Fatalf("timed out waiting for callbacks")
	}

	if got := atomic.LoadInt32(&maxActive); got != 1 {
		t.Fatalf("callbacks executed concurrently, maxActive=%d", got)
	}
}
