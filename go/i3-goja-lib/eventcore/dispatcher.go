package eventcore

import (
	"context"
	"fmt"
	"sync"
)

// DispatcherOptions configures SerialDispatcher behavior.
type DispatcherOptions struct {
	QueueSize int
}

// SerialDispatcher executes callbacks on one worker goroutine.
type SerialDispatcher struct {
	registry *CallbackRegistry
	queue    chan Event
	closeCh  chan struct{}
	once     sync.Once
	wg       sync.WaitGroup
}

func NewSerialDispatcher(registry *CallbackRegistry, opts DispatcherOptions) *SerialDispatcher {
	queueSize := opts.QueueSize
	if queueSize <= 0 {
		queueSize = 128
	}
	return &SerialDispatcher{
		registry: registry,
		queue:    make(chan Event, queueSize),
		closeCh:  make(chan struct{}),
	}
}

func (d *SerialDispatcher) Start(ctx context.Context) {
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case <-d.closeCh:
				return
			case event := <-d.queue:
				callbacks := d.registry.Snapshot(event.Topic)
				for _, cb := range callbacks {
					cb(event)
				}
			}
		}
	}()
}

func (d *SerialDispatcher) Enqueue(event Event) error {
	if event.Topic == "" {
		return fmt.Errorf("topic is required")
	}
	select {
	case <-d.closeCh:
		return fmt.Errorf("dispatcher closed")
	default:
	}
	d.queue <- event
	return nil
}

func (d *SerialDispatcher) Close() {
	d.once.Do(func() {
		close(d.closeCh)
		d.wg.Wait()
	})
}
