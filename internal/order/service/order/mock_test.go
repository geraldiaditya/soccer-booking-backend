package services

import (
	"context"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
	fielddto "soccer-booking-backend/internal/field/domain/dto"
	"soccer-booking-backend/internal/order/domain/dto"
	"soccer-booking-backend/internal/order/domain/models"
	orderRepo "soccer-booking-backend/internal/order/repository/order"
	orderFieldRepo "soccer-booking-backend/internal/order/repository/order_field"
	orderHistoryRepo "soccer-booking-backend/internal/order/repository/order_history"
	paymentdto "soccer-booking-backend/internal/payment/domain/dto"
	userdto "soccer-booking-backend/internal/user/domain/dto"
)

// MockRepositoryRegistry
type MockRepositoryRegistry struct {
	mock.Mock
}

func (m *MockRepositoryRegistry) GetOrder() orderRepo.IOrderRepository {
	args := m.Called()
	return args.Get(0).(orderRepo.IOrderRepository)
}

func (m *MockRepositoryRegistry) GetOrderHistory() orderHistoryRepo.IOrderHistoryRepository {
	args := m.Called()
	return args.Get(0).(orderHistoryRepo.IOrderHistoryRepository)
}

func (m *MockRepositoryRegistry) GetOrderField() orderFieldRepo.IOrderFieldRepository {
	args := m.Called()
	return args.Get(0).(orderFieldRepo.IOrderFieldRepository)
}

func (m *MockRepositoryRegistry) GetTx() *gorm.DB {
	args := m.Called()
	return args.Get(0).(*gorm.DB)
}

// MockOrderRepository
type MockOrderRepository struct {
	mock.Mock
}

func (m *MockOrderRepository) FindAllWithPagination(ctx context.Context, param *dto.OrderRequestParam) ([]models.Order, int64, error) {
	args := m.Called(ctx, param)
	if args.Get(0) == nil {
		return nil, args.Get(1).(int64), args.Error(2)
	}
	return args.Get(0).([]models.Order), args.Get(1).(int64), args.Error(2)
}

func (m *MockOrderRepository) FindByUserID(ctx context.Context, userID string) ([]models.Order, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Order), args.Error(1)
}

func (m *MockOrderRepository) FindByUUID(ctx context.Context, uuid string) (*models.Order, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Order), args.Error(1)
}

func (m *MockOrderRepository) Create(ctx context.Context, tx *gorm.DB, order *models.Order) (*models.Order, error) {
	args := m.Called(ctx, tx, order)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Order), args.Error(1)
}

func (m *MockOrderRepository) Update(ctx context.Context, tx *gorm.DB, uuid uuid.UUID, order *models.Order) error {
	args := m.Called(ctx, tx, uuid, order)
	return args.Error(0)
}

// MockOrderFieldRepository
type MockOrderFieldRepository struct {
	mock.Mock
}

func (m *MockOrderFieldRepository) FindByOrderID(ctx context.Context, orderID uint) ([]models.OrderField, error) {
	args := m.Called(ctx, orderID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.OrderField), args.Error(1)
}

func (m *MockOrderFieldRepository) Create(ctx context.Context, tx *gorm.DB, requests []models.OrderField) error {
	args := m.Called(ctx, tx, requests)
	return args.Error(0)
}

// MockOrderHistoryRepository
type MockOrderHistoryRepository struct {
	mock.Mock
}

func (m *MockOrderHistoryRepository) Create(ctx context.Context, tx *gorm.DB, request *dto.OrderHistoryRequest) error {
	args := m.Called(ctx, tx, request)
	return args.Error(0)
}

// MockUserService
type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) GetUserLogin(ctx context.Context) (*userdto.UserResponse, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userdto.UserResponse), args.Error(1)
}

func (m *MockUserService) GetUserByUUID(ctx context.Context, uuid string) (*userdto.UserResponse, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*userdto.UserResponse), args.Error(1)
}

// MockPaymentService
type MockPaymentService struct {
	mock.Mock
}

func (m *MockPaymentService) GetByUUID(ctx context.Context, uuid string) (*paymentdto.PaymentResponse, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*paymentdto.PaymentResponse), args.Error(1)
}

func (m *MockPaymentService) Create(ctx context.Context, request *paymentdto.PaymentRequest) (*paymentdto.PaymentResponse, error) {
	args := m.Called(ctx, request)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*paymentdto.PaymentResponse), args.Error(1)
}

// MockFieldScheduleService
type MockFieldScheduleService struct {
	mock.Mock
}

func (m *MockFieldScheduleService) GetByUUID(ctx context.Context, uuid string) (*fielddto.FieldScheduleResponse, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fielddto.FieldScheduleResponse), args.Error(1)
}

func (m *MockFieldScheduleService) UpdateStatus(ctx context.Context, request *fielddto.UpdateStatusFieldScheduleRequest) error {
	args := m.Called(ctx, request)
	return args.Error(0)
}
