package services

import (
	fielddto "soccer-booking-backend/internal/field/domain/dto"
	"soccer-booking-backend/internal/order/repository"
	orderservice "soccer-booking-backend/internal/order/service/order"
	paymentdto "soccer-booking-backend/internal/payment/domain/dto"
	userdto "soccer-booking-backend/internal/user/domain/dto"

	"context"
)

type UserService interface {
	GetUserLogin(context.Context) (*userdto.UserResponse, error)
	GetUserByUUID(context.Context, string) (*userdto.UserResponse, error)
}

type FieldScheduleService interface {
	GetByUUID(context.Context, string) (*fielddto.FieldScheduleResponse, error)
	UpdateStatus(context.Context, *fielddto.UpdateStatusFieldScheduleRequest) error
}

type PaymentService interface {
	GetByUUID(context.Context, string) (*paymentdto.PaymentResponse, error)
	Create(context.Context, *paymentdto.PaymentRequest) (*paymentdto.PaymentResponse, error)
}

func NewServiceRegistry(repository repositories.IRepositoryRegistry, userService UserService, fieldService FieldScheduleService, paymentService PaymentService) IServiceRegistry {
	return &Registry{
		repository:     repository,
		userService:    userService,
		fieldService:   fieldService,
		paymentService: paymentService,
	}
}

type IServiceRegistry interface {
	GetOrder() orderservice.IOrderService
}

type Registry struct {
	repository     repositories.IRepositoryRegistry
	userService    UserService
	fieldService   FieldScheduleService
	paymentService PaymentService
}

func (r *Registry) GetOrder() orderservice.IOrderService {
	return orderservice.NewOrderService(r.repository, r.userService, r.fieldService, r.paymentService)
}
