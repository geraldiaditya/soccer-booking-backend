package controllers

import (
	controllers "soccer-booking-backend/internal/payment/controller/http/payment"
	"soccer-booking-backend/internal/payment/service"
)

type Registry struct {
	service services.IServiceRegistry
}

func (r *Registry) GetPayment() controllers.IPaymentController {
	return controllers.NewPaymentController(r.service)
}

type IControllerRegistry interface {
	GetPayment() controllers.IPaymentController
}

func NewControllerRegistry(service services.IServiceRegistry) IControllerRegistry {
	return &Registry{service: service}
}
