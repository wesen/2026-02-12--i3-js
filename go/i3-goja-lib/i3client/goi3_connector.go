package i3client

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	i3 "go.i3wm.org/i3/v4"
)

// GoI3Connector is a Connector backed by go.i3wm.org/i3/v4.
type GoI3Connector struct{}

func NewGoI3Connector() *GoI3Connector {
	return &GoI3Connector{}
}

func (c *GoI3Connector) Command(_ context.Context, command string) ([]map[string]any, error) {
	if strings.TrimSpace(command) == "" {
		return nil, fmt.Errorf("command is required")
	}
	results, err := i3.RunCommand(command)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(results))
	for _, result := range results {
		m, err := toMap(result)
		if err != nil {
			return nil, fmt.Errorf("encode command result: %w", err)
		}
		out = append(out, m)
	}
	return out, nil
}

func (c *GoI3Connector) GetVersion(_ context.Context) (map[string]any, error) {
	version, err := i3.GetVersion()
	if err != nil {
		return nil, err
	}
	m, err := toMap(version)
	if err != nil {
		return nil, fmt.Errorf("encode version: %w", err)
	}
	return m, nil
}

func (c *GoI3Connector) GetWorkspaces(_ context.Context) ([]map[string]any, error) {
	workspaces, err := i3.GetWorkspaces()
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(workspaces))
	for _, workspace := range workspaces {
		m, err := toMap(workspace)
		if err != nil {
			return nil, fmt.Errorf("encode workspace: %w", err)
		}
		out = append(out, m)
	}
	return out, nil
}

func (c *GoI3Connector) Subscribe(ctx context.Context, topics []string, handler EventHandler) (Subscription, error) {
	if len(topics) == 0 {
		return nil, fmt.Errorf("at least one topic is required")
	}
	if handler == nil {
		return nil, fmt.Errorf("handler is required")
	}

	eventTypes := make([]i3.EventType, 0, len(topics))
	for _, topic := range topics {
		trimmed := strings.TrimSpace(topic)
		if trimmed == "" {
			return nil, fmt.Errorf("topic is required")
		}
		eventTypes = append(eventTypes, i3.EventType(trimmed))
	}

	receiver := i3.Subscribe(eventTypes...)
	subCtx, cancel := context.WithCancel(ctx)
	sub := &goI3Subscription{
		receiver: receiver,
		cancel:   cancel,
		done:     make(chan struct{}),
	}

	go func() {
		defer close(sub.done)
		for receiver.Next() {
			select {
			case <-subCtx.Done():
				return
			default:
			}
			topic, payload, err := normalizeEvent(receiver.Event())
			if err != nil {
				continue
			}
			if err := handler(subCtx, Event{Topic: topic, Payload: payload}); err != nil {
				continue
			}
		}

		sub.mu.Lock()
		defer sub.mu.Unlock()
		if err := receiver.Close(); err != nil {
			sub.err = err
		}
	}()

	go func() {
		<-subCtx.Done()
		_ = receiver.Close()
	}()

	return sub, nil
}

type goI3Subscription struct {
	receiver *i3.EventReceiver
	cancel   context.CancelFunc
	done     chan struct{}
	once     sync.Once

	mu  sync.Mutex
	err error
}

func (s *goI3Subscription) Close() error {
	s.once.Do(func() {
		s.cancel()
		_ = s.receiver.Close()
		<-s.done
	})

	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}

func normalizeEvent(event any) (string, map[string]any, error) {
	payload, err := toMap(event)
	if err != nil {
		return "", nil, err
	}

	base := "i3.unknown"
	change := ""

	switch ev := event.(type) {
	case i3.WorkspaceEvent:
		base = "i3.workspace"
		change = ev.Change
	case i3.WindowEvent:
		base = "i3.window"
		change = ev.Change
	case i3.OutputEvent:
		base = "i3.output"
		change = ev.Change
	case i3.ModeEvent:
		base = "i3.mode"
		change = ev.Change
	case i3.ShutdownEvent:
		base = "i3.shutdown"
		change = ev.Change
	case i3.BindingEvent:
		base = "i3.binding"
		change = ev.Change
	case i3.BarconfigUpdateEvent:
		base = "i3.barconfig_update"
	case i3.TickEvent:
		base = "i3.tick"
	}

	if change != "" {
		return base + "." + change, payload, nil
	}
	return base, payload, nil
}

func toMap(v any) (map[string]any, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = map[string]any{}
	}
	return out, nil
}
