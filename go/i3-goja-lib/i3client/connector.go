package i3client

import "context"

// Event is a normalized connector event payload.
type Event struct {
	Topic   string
	Payload map[string]any
}

// EventHandler receives i3 events emitted by a Connector subscription.
type EventHandler func(ctx context.Context, event Event) error

// Subscription represents an active connector event subscription.
type Subscription interface {
	Close() error
}

// Connector abstracts i3 command/query/event operations.
type Connector interface {
	Command(ctx context.Context, command string) ([]map[string]any, error)
	GetVersion(ctx context.Context) (map[string]any, error)
	GetWorkspaces(ctx context.Context) ([]map[string]any, error)
	Subscribe(ctx context.Context, topics []string, handler EventHandler) (Subscription, error)
}
