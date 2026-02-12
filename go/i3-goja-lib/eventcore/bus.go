package eventcore

import "context"

// Handler receives one event from a topic subscription.
type Handler func(ctx context.Context, event Event) error

// Subscription controls an active topic subscription.
type Subscription interface {
	Close() error
}

// EventBus abstracts transport details for publish/subscribe.
type EventBus interface {
	Publish(ctx context.Context, event Event) error
	Subscribe(ctx context.Context, topic string, handler Handler) (Subscription, error)
	Close() error
}
