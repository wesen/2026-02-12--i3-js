package eventcore

import (
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
)

// Callback is invoked by the serial dispatcher.
type Callback func(event Event)

// CallbackRegistry holds topic-scoped callback subscriptions.
type CallbackRegistry struct {
	mu      sync.RWMutex
	nextID  uint64
	byTopic map[string]map[uint64]Callback
}

func NewCallbackRegistry() *CallbackRegistry {
	return &CallbackRegistry{byTopic: map[string]map[uint64]Callback{}}
}

// Add registers callback for a topic and returns an unsubscribe function.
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

// Snapshot returns callbacks in deterministic registration order.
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
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	callbacks := make([]Callback, 0, len(ids))
	for _, id := range ids {
		callbacks = append(callbacks, topicMap[id])
	}
	return callbacks
}
