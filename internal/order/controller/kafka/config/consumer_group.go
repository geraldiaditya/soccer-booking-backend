package kafka

import (
	"context"

	"github.com/IBM/sarama"
	"soccer-booking-backend/config"
	sharedkafka "soccer-booking-backend/internal/shared/kafka"
)

type TopicName = sharedkafka.TopicName
type Handler = sharedkafka.Handler
type ConsumerGroup = sharedkafka.ConsumerGroupHandler

func NewConsumerGroup() *ConsumerGroup {
	return sharedkafka.NewConsumerGroupHandler(config.Config.Kafka.MaxRetry)
}

// NewConsumerRunner creates the monolith Kafka consumer lifecycle runner.
func NewConsumerRunner() (*sharedkafka.ConsumerRunner, error) {
	return sharedkafka.NewConsumerRunner(
		config.Config.Kafka.Brokers,
		config.Config.Kafka.GroupID,
		config.Config.Kafka.Topics,
		config.Config.Kafka.MaxRetry,
	)
}

// Ensure aliases keep the expected handler signature in this package.
var _ Handler = func(ctx context.Context, msg *sarama.ConsumerMessage) error { return nil }
