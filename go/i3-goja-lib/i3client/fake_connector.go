package i3client

import (
	"context"
	"fmt"
	"sync"
)

// FakeConnector is a deterministic in-memory Connector for tests.
type FakeConnector struct {
	mu sync.Mutex

	CommandResult    []map[string]any
	CommandErr       error
	VersionResult    map[string]any
	VersionErr       error
	WorkspacesResult []map[string]any
	WorkspacesErr    error
	SubscribeErr     error

	handler      EventHandler
	subscription *fakeSubscription

	SubscribeCalls int
	LastTopics     []string
}

func NewFakeConnector() *FakeConnector {
	return &FakeConnector{
		VersionResult: map[string]any{},
	}
}

func (f *FakeConnector) Command(_ context.Context, _ string) ([]map[string]any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.CommandErr != nil {
		return nil, f.CommandErr
	}
	return cloneSliceMaps(f.CommandResult), nil
}

func (f *FakeConnector) GetVersion(_ context.Context) (map[string]any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.VersionErr != nil {
		return nil, f.VersionErr
	}
	return cloneMap(f.VersionResult), nil
}

func (f *FakeConnector) GetWorkspaces(_ context.Context) ([]map[string]any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.WorkspacesErr != nil {
		return nil, f.WorkspacesErr
	}
	return cloneSliceMaps(f.WorkspacesResult), nil
}

func (f *FakeConnector) Subscribe(_ context.Context, topics []string, handler EventHandler) (Subscription, error) {
	if handler == nil {
		return nil, fmt.Errorf("handler is required")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.SubscribeErr != nil {
		return nil, f.SubscribeErr
	}
	f.SubscribeCalls++
	f.LastTopics = append([]string(nil), topics...)
	f.handler = handler
	f.subscription = &fakeSubscription{}
	return f.subscription, nil
}

func (f *FakeConnector) Emit(ctx context.Context, topic string, payload map[string]any) error {
	f.mu.Lock()
	handler := f.handler
	sub := f.subscription
	f.mu.Unlock()

	if sub != nil && sub.IsClosed() {
		return fmt.Errorf("subscription is closed")
	}
	if handler == nil {
		return fmt.Errorf("no active subscription")
	}
	return handler(ctx, Event{Topic: topic, Payload: cloneMap(payload)})
}

type fakeSubscription struct {
	mu     sync.Mutex
	closed bool
}

func (s *fakeSubscription) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

func (s *fakeSubscription) IsClosed() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed
}

func cloneMap(in map[string]any) map[string]any {
	if in == nil {
		return map[string]any{}
	}
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func cloneSliceMaps(in []map[string]any) []map[string]any {
	if in == nil {
		return nil
	}
	out := make([]map[string]any, 0, len(in))
	for _, m := range in {
		out = append(out, cloneMap(m))
	}
	return out
}
