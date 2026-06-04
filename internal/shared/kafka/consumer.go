package kafka

import (
	"context"
	"fmt"
	"sync"

	"github.com/IBM/sarama"
	"github.com/sirupsen/logrus"
)

type TopicName string
type Handler func(ctx context.Context, msg *sarama.ConsumerMessage) error

// ConsumerGroupHandler dispatches consumed messages to per-topic handlers.
type ConsumerGroupHandler struct {
	handlers map[TopicName]Handler
	maxRetry int
}

func NewConsumerGroupHandler(maxRetry int) *ConsumerGroupHandler {
	if maxRetry <= 0 {
		maxRetry = 1
	}
	return &ConsumerGroupHandler{
		handlers: make(map[TopicName]Handler),
		maxRetry: maxRetry,
	}
}

func (h *ConsumerGroupHandler) RegisterHandler(topic TopicName, handler Handler) {
	h.handlers[topic] = handler
	logrus.Infof("registered kafka handler for topic: %s", topic)
}

func (h *ConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	logrus.Infof("setup kafka consumer group")
	return nil
}

func (h *ConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	logrus.Infof("cleanup kafka consumer group")
	return nil
}

func (h *ConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	for message := range claim.Messages() {
		handler, ok := h.handlers[TopicName(message.Topic)]
		if !ok {
			logrus.Errorf("kafka topic %s has no registered handler", message.Topic)
			session.MarkMessage(message, "")
			continue
		}

		var err error
		for attempt := 1; attempt <= h.maxRetry; attempt++ {
			err = handler(session.Context(), message)
			if err == nil {
				break
			}
			logrus.Errorf("failed to handle kafka message topic=%s attempt=%d error=%v", message.Topic, attempt, err)
		}
		if err != nil {
			logrus.Errorf("kafka poison pill skipped topic=%s error=%v", message.Topic, err)
		}
		session.MarkMessage(message, "")
	}
	return nil
}

// ConsumerRunner owns a Sarama consumer group lifecycle and can be stopped with context cancellation.
type ConsumerRunner struct {
	brokers []string
	groupID string
	topics  []string
	handler *ConsumerGroupHandler
	group   sarama.ConsumerGroup
	mu      sync.Mutex
}

func NewConsumerRunner(brokers []string, groupID string, topics []string, maxRetry int) (*ConsumerRunner, error) {
	if len(brokers) == 0 {
		return nil, fmt.Errorf("kafka brokers are required")
	}
	if groupID == "" {
		return nil, fmt.Errorf("kafka group id is required")
	}
	if len(topics) == 0 {
		return nil, fmt.Errorf("kafka topics are required")
	}

	cfg := sarama.NewConfig()
	cfg.Consumer.Group.Rebalance.Strategy = sarama.NewBalanceStrategyRoundRobin()
	cfg.Consumer.Offsets.Initial = sarama.OffsetOldest

	group, err := sarama.NewConsumerGroup(brokers, groupID, cfg)
	if err != nil {
		return nil, fmt.Errorf("create kafka consumer group: %w", err)
	}

	return &ConsumerRunner{
		brokers: brokers,
		groupID: groupID,
		topics:  topics,
		handler: NewConsumerGroupHandler(maxRetry),
		group:   group,
	}, nil
}

func (r *ConsumerRunner) Handler() *ConsumerGroupHandler {
	return r.handler
}

func (r *ConsumerRunner) RegisterHandler(topic TopicName, handler Handler) {
	r.handler.RegisterHandler(topic, handler)
}

func (r *ConsumerRunner) Start(ctx context.Context) error {
	for {
		if err := r.group.Consume(ctx, r.topics, r.handler); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("consume kafka topics: %w", err)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

func (r *ConsumerRunner) Stop() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.group == nil {
		return nil
	}
	if err := r.group.Close(); err != nil {
		return fmt.Errorf("close kafka consumer group: %w", err)
	}
	r.group = nil
	return nil
}
