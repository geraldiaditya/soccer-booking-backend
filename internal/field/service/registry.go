package services

import (
	"soccer-booking-backend/internal/field/repository"
	fieldService "soccer-booking-backend/internal/field/service/field"
	fieldScheduleService "soccer-booking-backend/internal/field/service/field_schedule"
	timeService "soccer-booking-backend/internal/field/service/time"
	"soccer-booking-backend/internal/shared/common/gcs"
)

func NewServiceRegistry(repository repositories.IRepositoryRegistry, gcs gcs.IGSClient) IServiceRegistry {
	return &Registry{repository: repository, gcs: gcs}
}

type IServiceRegistry interface {
	GetField() fieldService.IFieldService
	GetFieldSchedule() fieldScheduleService.IFieldScheduleService
	GetTime() timeService.ITimeService
}

type Registry struct {
	repository repositories.IRepositoryRegistry
	gcs        gcs.IGSClient
}

func (r *Registry) GetField() fieldService.IFieldService {
	return fieldService.NewFieldService(r.repository, r.gcs)
}

func (r *Registry) GetFieldSchedule() fieldScheduleService.IFieldScheduleService {
	return fieldScheduleService.NewFieldScheduleService(r.repository)
}

func (r *Registry) GetTime() timeService.ITimeService {
	return timeService.NewTimeService(r.repository)
}
