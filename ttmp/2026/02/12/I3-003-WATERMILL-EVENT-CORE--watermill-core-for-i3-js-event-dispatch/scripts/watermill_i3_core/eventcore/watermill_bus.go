package eventcore

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
)

// GoChannelBus is an EventBus implementation built on Watermill's in-memory gochannel pub/sub.
type GoChannelBus struct {
	pubsub *gochannel.GoChannel
}

// NewGoChannelBus creates a Watermill-backed in-memory event bus.
func NewGoChannelBus() *GoChannelBus {
	logger := watermill.NopLogger{}
	return &GoChannelBus{
		pubsub: gochannel.NewGoChannel(gochannel.Config{}, logger),
	}
}

// Close shuts down the Watermill bus.
func (b *GoChannelBus) Close() error {
	return b.pubsub.Close()
}

// Publish emits one event to its topic.
func (b *GoChannelBus) Publish(ctx context.Context, event I3Event) error {
	_ = ctx // gochannel publish is sync and does not use context.

	if event.Topic == "" {
		return fmt.Errorf("event topic is required")
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	msg := message.NewMessage(watermill.NewUUID(), payload)
	return b.pubsub.Publish(event.Topic, msg)
}

// Subscribe registers a topic handler and processes messages sequentially per subscription.
func (b *GoChannelBus) Subscribe(ctx context.Context, topic string, handler Handler) (Subscription, error) {
	if topic == "" {
		return nil, fmt.Errorf("topic is required")
	}
	if handler == nil {
		return nil, fmt.Errorf("handler is required")
	}

	msgs, err := b.pubsub.Subscribe(ctx, topic)
	if err != nil {
		return nil, fmt.Errorf("subscribe: %w", err)
	}

	subCtx, cancel := context.WithCancel(ctx)
	s := &goChannelSubscription{cancel: cancel}
	s.wg.Add(1)

	go func() {
		defer s.wg.Done()
		for {
			select {
			case <-subCtx.Done():
				return
			case msg, ok := <-msgs:
				if !ok {
					return
				}

				var event I3Event
				if err := json.Unmarshal(msg.Payload, &event); err != nil {
					msg.Nack()
					continue
				}

				if err := handler(subCtx, event); err != nil {
					msg.Nack()
					continue
				}
				msg.Ack()
			}
		}
	}()

	return s, nil
}

type goChannelSubscription struct {
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func (s *goChannelSubscription) Close() error {
	s.cancel()
	s.wg.Wait()
	return nil
}
