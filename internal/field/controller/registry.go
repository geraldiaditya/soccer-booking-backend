package controllers

import (
	fieldController "soccer-booking-backend/internal/field/controller/field"
	fieldScheduleController "soccer-booking-backend/internal/field/controller/field_schedule"
	timeController "soccer-booking-backend/internal/field/controller/time"
	"soccer-booking-backend/internal/field/service"
)

type IControllerRegistry interface {
	GetField() fieldController.IFieldController
	GetFieldSchedule() fieldScheduleController.IFieldScheduleController
	GetTime() timeController.ITimeController
}

func NewControllerRegistry(service services.IServiceRegistry) IControllerRegistry {
	return &Registry{service: service}
}

type Registry struct {
	service services.IServiceRegistry
}

func (r *Registry) GetField() fieldController.IFieldController {
	return fieldController.NewFieldController(r.service)
}

func (r *Registry) GetFieldSchedule() fieldScheduleController.IFieldScheduleController {
	return fieldScheduleController.NewFieldScheduleController(r.service)
}

func (r *Registry) GetTime() timeController.ITimeController {
	return timeController.NewTimeController(r.service)
}
