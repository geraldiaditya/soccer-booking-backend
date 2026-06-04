package controllers

import (
	controllers "soccer-booking-backend/internal/order/controller/http/order"
	"soccer-booking-backend/internal/order/service"
)

func NewControllerRegistry(service services.IServiceRegistry) IControllerRegistry {
	return &Registry{service: service}
}

type Registry struct {
	service services.IServiceRegistry
}

func (r *Registry) GetOrder() controllers.IOrderController {
	return controllers.NewOrderController(r.service)
}

type IControllerRegistry interface {
	GetOrder() controllers.IOrderController
}
