package services

import (
	clients "soccer-booking-backend/internal/payment/client/midtrans"
	"soccer-booking-backend/internal/payment/controller/kafka"
	"soccer-booking-backend/internal/payment/repository"
	services "soccer-booking-backend/internal/payment/service/payment"
	"soccer-booking-backend/internal/shared/common/gcs"
)

type Registry struct {
	repository repositories.IRepositoryRegistry
	gcs        gcs.IGSClient
	kafka      kafka.IKafkaRegistry
	midtrans   clients.IMidTransClient
}

type IServiceRegistry interface {
	GetPayment() services.IPaymentService
}

func NewServiceRegistry(
	repository repositories.IRepositoryRegistry,
	gcs gcs.IGSClient,
	kafka kafka.IKafkaRegistry,
	midtrans clients.IMidTransClient) IServiceRegistry {
	return &Registry{
		repository: repository,
		gcs:        gcs,
		kafka:      kafka,
		midtrans:   midtrans,
	}
}

func (r *Registry) GetPayment() services.IPaymentService {
	return services.NewPaymentService(r.repository, r.gcs, r.kafka, r.midtrans)
}
