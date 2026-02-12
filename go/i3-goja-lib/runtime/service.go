package runtime

import (
	"context"
	"fmt"
	"sync"
	"time"

	"i3-goja-lib/eventcore"
	"i3-goja-lib/i3client"
)

const internalEventTopic = "__i3.events"

// Options configures Service.
type Options struct {
	QueueSize int
}

// Service wires connector -> bus -> dispatcher -> callback queue.
type Service struct {
	connector i3client.Connector
	bus       eventcore.EventBus

	hookRegistry      *HookRegistry
	bridgeRegistry    *eventcore.CallbackRegistry
	dispatcher        *eventcore.SerialDispatcher
	bridge            *eventcore.TopicBridge
	connectorSub      i3client.Subscription
	bridgeUnsubscribe map[string]func()

	queue chan eventcore.Event

	mu      sync.Mutex
	started bool
}

func NewService(connector i3client.Connector, bus eventcore.EventBus, opts Options) *Service {
	queueSize := opts.QueueSize
	if queueSize <= 0 {
		queueSize = 128
	}

	bridgeRegistry := eventcore.NewCallbackRegistry()
	dispatcher := eventcore.NewSerialDispatcher(bridgeRegistry, eventcore.DispatcherOptions{QueueSize: queueSize})
	bridge := eventcore.NewTopicBridge(bus, dispatcher)

	return &Service{
		connector:         connector,
		bus:               bus,
		hookRegistry:      NewHookRegistry(),
		bridgeRegistry:    bridgeRegistry,
		dispatcher:        dispatcher,
		bridge:            bridge,
		bridgeUnsubscribe: map[string]func(){},
		queue:             make(chan eventcore.Event, queueSize),
	}
}

func (s *Service) Command(ctx context.Context, command string) ([]map[string]any, error) {
	return s.connector.Command(ctx, command)
}

func (s *Service) GetVersion(ctx context.Context) (map[string]any, error) {
	return s.connector.GetVersion(ctx)
}

func (s *Service) GetWorkspaces(ctx context.Context) ([]map[string]any, error) {
	return s.connector.GetWorkspaces(ctx)
}

// On registers an event hook executed when Poll drains queued events.
func (s *Service) On(topic string, hook Hook) (func(), error) {
	return s.hookRegistry.Add(topic, hook)
}

// StartEvents subscribes connector topics and starts the processing pipeline.
func (s *Service) StartEvents(ctx context.Context, topics []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.started {
		return fmt.Errorf("events already started")
	}
	if len(topics) == 0 {
		return fmt.Errorf("at least one topic is required")
	}

	s.dispatcher.Start(ctx)
	for _, topic := range topics {
		if topic == "" {
			return fmt.Errorf("topic is required")
		}
	}

	if _, ok := s.bridgeUnsubscribe[internalEventTopic]; !ok {
		unsub, err := s.bridgeRegistry.Add(internalEventTopic, func(event eventcore.Event) {
			topic := event.Metadata["event_topic"]
			if topic == "" {
				return
			}
			event.Topic = topic
			s.queue <- event
		})
		if err != nil {
			return fmt.Errorf("register bridge callback: %w", err)
		}
		if err := s.bridge.AttachTopic(ctx, internalEventTopic); err != nil {
			unsub()
			return fmt.Errorf("attach internal topic: %w", err)
		}
		s.bridgeUnsubscribe[internalEventTopic] = unsub
	}

	sub, err := s.connector.Subscribe(ctx, topics, func(_ context.Context, event i3client.Event) error {
		return s.bus.Publish(ctx, eventcore.Event{
			Topic:     internalEventTopic,
			Timestamp: time.Now().UTC(),
			Payload:   event.Payload,
			Metadata:  map[string]string{"event_topic": event.Topic},
		})
	})
	if err != nil {
		for _, unsub := range s.bridgeUnsubscribe {
			unsub()
		}
		s.bridgeUnsubscribe = map[string]func(){}
		return fmt.Errorf("subscribe connector: %w", err)
	}

	s.connectorSub = sub
	s.started = true
	return nil
}

// StopEvents closes connector and bridge subscriptions.
func (s *Service) StopEvents() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.started {
		return nil
	}

	if s.connectorSub != nil {
		if err := s.connectorSub.Close(); err != nil {
			return err
		}
		s.connectorSub = nil
	}
	if err := s.bridge.Close(); err != nil {
		return err
	}
	for _, unsub := range s.bridgeUnsubscribe {
		unsub()
	}
	s.bridgeUnsubscribe = map[string]func(){}
	s.dispatcher.Close()
	s.started = false

	return nil
}

// Poll drains up to max queued events and executes registered hooks.
func (s *Service) Poll(max int) int {
	if max <= 0 {
		max = 64
	}
	handled := 0
	for handled < max {
		select {
		case event := <-s.queue:
			hooks := s.hookRegistry.Snapshot(event.Topic)
			for _, hook := range hooks {
				hook(event)
			}
			handled++
		default:
			return handled
		}
	}
	return handled
}
