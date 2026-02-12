package runtime

import (
	"fmt"
	"sort"
	"sync"
	"sync/atomic"

	"i3-goja-lib/eventcore"
)

// Hook receives one event when drained from Poll.
type Hook func(event eventcore.Event)

// HookRegistry stores user callbacks by topic.
type HookRegistry struct {
	mu      sync.RWMutex
	nextID  uint64
	byTopic map[string]map[uint64]Hook
}

func NewHookRegistry() *HookRegistry {
	return &HookRegistry{byTopic: map[string]map[uint64]Hook{}}
}

func (r *HookRegistry) Add(topic string, hook Hook) (func(), error) {
	if topic == "" {
		return nil, fmt.Errorf("topic is required")
	}
	if hook == nil {
		return nil, fmt.Errorf("hook is required")
	}

	id := atomic.AddUint64(&r.nextID, 1)
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.byTopic[topic]; !ok {
		r.byTopic[topic] = map[uint64]Hook{}
	}
	r.byTopic[topic][id] = hook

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

func (r *HookRegistry) Snapshot(topic string) []Hook {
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

	hooks := make([]Hook, 0, len(ids))
	for _, id := range ids {
		hooks = append(hooks, topicMap[id])
	}
	return hooks
}
