package eventcore

import (
	"context"
	"fmt"
	"sync"
)

// TopicBridge subscribes bus topics and forwards each event to dispatcher.
type TopicBridge struct {
	bus        EventBus
	dispatcher *SerialDispatcher

	mu   sync.Mutex
	subs []Subscription
}

func NewTopicBridge(bus EventBus, dispatcher *SerialDispatcher) *TopicBridge {
	return &TopicBridge{bus: bus, dispatcher: dispatcher}
}

func (b *TopicBridge) AttachTopic(ctx context.Context, topic string) error {
	sub, err := b.bus.Subscribe(ctx, topic, func(_ context.Context, event Event) error {
		if err := b.dispatcher.Enqueue(event); err != nil {
			return fmt.Errorf("enqueue event: %w", err)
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
