package kafka

import (
	kafka "soccer-booking-backend/internal/order/controller/kafka/payment"
	"soccer-booking-backend/internal/order/service"
)

type Registry struct {
	service services.IServiceRegistry
}

func (k *Registry) GetPayment() kafka.IPaymentKafka {
	return kafka.NewPaymentKafka(k.service)
}

func NewKafkaRegistry(service services.IServiceRegistry) IKafkaRegistry {
	return &Registry{service: service}
}

type IKafkaRegistry interface {
	GetPayment() kafka.IPaymentKafka
}
