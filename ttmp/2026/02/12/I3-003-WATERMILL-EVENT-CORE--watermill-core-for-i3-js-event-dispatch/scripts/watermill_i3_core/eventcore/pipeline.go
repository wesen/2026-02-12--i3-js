package eventcore

import (
	"context"
	"fmt"
	"sync"
)

// TopicBridge subscribes bus topics and forwards events into the serial dispatcher.
type TopicBridge struct {
	bus        EventBus
	dispatcher *SerialDispatcher

	mu   sync.Mutex
	subs []Subscription
}

// NewTopicBridge creates a bus-to-dispatcher bridge.
func NewTopicBridge(bus EventBus, dispatcher *SerialDispatcher) *TopicBridge {
	return &TopicBridge{
		bus:        bus,
		dispatcher: dispatcher,
	}
}

// AttachTopic subscribes one topic and forwards each event to dispatcher.Enqueue.
func (b *TopicBridge) AttachTopic(ctx context.Context, topic string) error {
	sub, err := b.bus.Subscribe(ctx, topic, func(_ context.Context, event I3Event) error {
		if err := b.dispatcher.Enqueue(event); err != nil {
			return fmt.Errorf("enqueue to dispatcher: %w", err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs = append(b.subs, sub)
	return nil
}

// Close closes all topic subscriptions.
func (b *TopicBridge) Close() error {
	b.mu.Lock()
	subs := b.subs
	b.subs = nil
	b.mu.Unlock()

	for _, sub := range subs {
		_ = sub.Close()
	}
	return nil
}
