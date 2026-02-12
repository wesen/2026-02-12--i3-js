package eventcore

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

// Callback receives an event on the serialized dispatch worker.
type Callback func(ctx context.Context, event I3Event)

// CallbackRegistry stores topic-scoped callback subscriptions.
type CallbackRegistry struct {
	mu      sync.RWMutex
	nextID  uint64
	byTopic map[string]map[uint64]Callback
}

// NewCallbackRegistry creates an empty callback registry.
func NewCallbackRegistry() *CallbackRegistry {
	return &CallbackRegistry{
		byTopic: map[string]map[uint64]Callback{},
	}
}

// Add registers one callback for a topic and returns an unsubscribe function.
func (r *CallbackRegistry) Add(topic string, cb Callback) (func(), error) {
	if topic == "" {
		return nil, fmt.Errorf("topic is required")
	}
	if cb == nil {
		return nil, fmt.Errorf("callback is required")
	}

	id := atomic.AddUint64(&r.nextID, 1)

	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byTopic[topic]; !ok {
		r.byTopic[topic] = map[uint64]Callback{}
	}
	r.byTopic[topic][id] = cb

	return func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if topicMap, ok := r.byTopic[topic]; ok {
			delete(topicMap, id)
			if len(topicMap) == 0 {
				delete(r.byTopic, topic)
			}
		}
	}, nil
}

// Snapshot returns callbacks for a topic in registration order by ID.
func (r *CallbackRegistry) Snapshot(topic string) []Callback {
	r.mu.RLock()
	defer r.mu.RUnlock()
	topicMap, ok := r.byTopic[topic]
	if !ok || len(topicMap) == 0 {
		return nil
	}

	ids := make([]uint64, 0, len(topicMap))
	for id := range topicMap {
		ids = append(ids, id)
	}
	for i := 0; i < len(ids)-1; i++ {
		for j := i + 1; j < len(ids); j++ {
			if ids[i] > ids[j] {
				ids[i], ids[j] = ids[j], ids[i]
			}
		}
	}

	callbacks := make([]Callback, 0, len(ids))
	for _, id := range ids {
		callbacks = append(callbacks, topicMap[id])
	}
	return callbacks
}

// DispatcherOptions configures SerialDispatcher behavior.
type DispatcherOptions struct {
	QueueSize int
}

// SerialDispatcher executes callbacks on one worker goroutine.
type SerialDispatcher struct {
	registry *CallbackRegistry
	queue    chan I3Event
	closeCh  chan struct{}
	wg       sync.WaitGroup
	once     sync.Once
}

// NewSerialDispatcher creates a callback dispatcher with one worker.
func NewSerialDispatcher(registry *CallbackRegistry, opts DispatcherOptions) *SerialDispatcher {
	queueSize := opts.QueueSize
	if queueSize <= 0 {
		queueSize = 128
	}
	return &SerialDispatcher{
		registry: registry,
		queue:    make(chan I3Event, queueSize),
		closeCh:  make(chan struct{}),
	}
}

// Start starts the dispatch worker and exits when context is done.
func (d *SerialDispatcher) Start(ctx context.Context) {
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case <-d.closeCh:
				return
			case event := <-d.queue:
				callbacks := d.registry.Snapshot(event.Topic)
				for _, cb := range callbacks {
					cb(ctx, event)
				}
			}
		}
	}()
}

// Enqueue schedules one event for serialized callback execution.
func (d *SerialDispatcher) Enqueue(event I3Event) error {
	if event.Topic == "" {
		return fmt.Errorf("topic is required")
	}

	select {
	case <-d.closeCh:
		return fmt.Errorf("dispatcher closed")
	default:
	}

	d.queue <- event
	return nil
}

// Close stops the dispatch worker.
func (d *SerialDispatcher) Close() {
	d.once.Do(func() {
		close(d.closeCh)
		d.wg.Wait()
	})
}
