package controllers

import (
	controllers "soccer-booking-backend/internal/user/controller/user"
	"soccer-booking-backend/internal/user/service"
)

type Registry struct {
	service services.IServiceRegistry
}

type IControllerRegistry interface {
	GetUserController() controllers.IUserController
}

func NewControllerRegistry(service services.IServiceRegistry) IControllerRegistry {
	return &Registry{service: service}
}
func (r *Registry) GetUserController() controllers.IUserController {
	return controllers.NewUserController(r.service)
}
