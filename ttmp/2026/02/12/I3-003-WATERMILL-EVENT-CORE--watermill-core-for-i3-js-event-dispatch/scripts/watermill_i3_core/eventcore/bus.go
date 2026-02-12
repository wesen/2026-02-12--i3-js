package eventcore

import "context"

// Handler receives one event from a topic subscription.
type Handler func(ctx context.Context, event I3Event) error

// Subscription controls an active topic subscription.
type Subscription interface {
	Close() error
}

// EventBus is the internal transport contract used by the i3 JS API runtime.
type EventBus interface {
	Publish(ctx context.Context, event I3Event) error
	Subscribe(ctx context.Context, topic string, handler Handler) (Subscription, error)
	Close() error
}
