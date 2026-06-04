package kafka

import (
	"fmt"

	"github.com/IBM/sarama"
	"github.com/sirupsen/logrus"
)

// IProducer is the monolith-wide Kafka producer contract used by payment.
type IProducer interface {
	ProduceMessage(topic string, data []byte) error
	Close() error
}

// Producer wraps a single Sarama sync producer shared by the monolith.
type Producer struct {
	producer sarama.SyncProducer
}

func NewProducer(brokers []string, maxRetry int) (IProducer, error) {
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	config.Producer.Return.Errors = true
	config.Producer.RequiredAcks = sarama.WaitForAll
	config.Producer.Retry.Max = maxRetry

	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return nil, fmt.Errorf("create kafka producer: %w", err)
	}
	return NewProducerWithSyncProducer(producer), nil
}

func NewProducerWithSyncProducer(producer sarama.SyncProducer) IProducer {
	return &Producer{producer: producer}
}

func (p *Producer) ProduceMessage(topic string, data []byte) error {
	if p.producer == nil {
		return fmt.Errorf("kafka producer is not initialized")
	}

	message := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(data),
	}
	partition, offset, err := p.producer.SendMessage(message)
	if err != nil {
		return fmt.Errorf("send kafka message to topic %q: %w", topic, err)
	}
	logrus.Infof("message sent to topic(%s)/partition(%d) at offset (%d)", topic, partition, offset)
	return nil
}

func (p *Producer) Close() error {
	if p.producer == nil {
		return nil
	}
	if err := p.producer.Close(); err != nil {
		return fmt.Errorf("close kafka producer: %w", err)
	}
	return nil
}
