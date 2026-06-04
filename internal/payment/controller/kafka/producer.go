package kafka

import (
	sharedkafka "soccer-booking-backend/internal/shared/kafka"

	"github.com/IBM/sarama"
)

type IKafka = sharedkafka.IProducer

type Kafka = sharedkafka.Producer

func NewKafkaProducer(brokers []string, maxRetry int) (IKafka, error) {
	return sharedkafka.NewProducer(brokers, maxRetry)
}

func NewKafkaProducerWithSyncProducer(producer sarama.SyncProducer) IKafka {
	return sharedkafka.NewProducerWithSyncProducer(producer)
}
