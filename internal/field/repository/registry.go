package repositories

import (
	"context"
	"gorm.io/gorm"
	fieldRepo "soccer-booking-backend/internal/field/repository/field"
	fieldScheduleRepo "soccer-booking-backend/internal/field/repository/field_schedule"
	timeRepo "soccer-booking-backend/internal/field/repository/time"
)

type IRepositoryRegistry interface {
	GetField() fieldRepo.IFieldRepository
	GetFieldSchedule() fieldScheduleRepo.IFieldScheduleRepository
	GetTime() timeRepo.ITimeRepository
	WithTransaction(context.Context, func(IRepositoryRegistry) error) error
}

func NewRepositoryRegistry(db *gorm.DB) IRepositoryRegistry {
	return &Registry{db: db}
}

type Registry struct {
	db *gorm.DB
}

func (r *Registry) GetField() fieldRepo.IFieldRepository {
	return fieldRepo.NewFieldRepository(r.db)
}

func (r *Registry) GetFieldSchedule() fieldScheduleRepo.IFieldScheduleRepository {
	return fieldScheduleRepo.NewFieldScheduleRepository(r.db)
}

func (r *Registry) GetTime() timeRepo.ITimeRepository {
	return timeRepo.NewTimeRepository(r.db)
}

func (r *Registry) WithTransaction(ctx context.Context, fn func(IRepositoryRegistry) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(NewRepositoryRegistry(tx))
	})
}
