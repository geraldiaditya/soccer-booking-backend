package repositories

import (
	"context"
	"gorm.io/gorm"
	"soccer-booking-backend/internal/order/domain/dto"
	"soccer-booking-backend/internal/order/domain/models"
	"soccer-booking-backend/internal/shared/common"
)

func NewOrderHistoryRepository(db *gorm.DB) IOrderHistoryRepository {
	return &OrderHistoryRepository{db: db}
}

type OrderHistoryRepository struct {
	db *gorm.DB
}

func (o *OrderHistoryRepository) Create(ctx context.Context, tx *gorm.DB, request *dto.OrderHistoryRequest) error {
	orderHistory := &models.OrderHistory{
		OrderID: request.OrderID,
		Status:  request.Status,
	}
	err := tx.WithContext(ctx).Create(&orderHistory).Error
	if err != nil {
		return common.WrapError(common.ErrSQLError)
	}
	return nil
}

type IOrderHistoryRepository interface {
	Create(context.Context, *gorm.DB, *dto.OrderHistoryRequest) error
}
