package repositories

import (
	"context"
	"gorm.io/gorm"
	"soccer-booking-backend/internal/order/domain/models"
	"soccer-booking-backend/internal/shared/common"
)

func NewOrderFieldRepository(db *gorm.DB) IOrderFieldRepository {
	return &OrderFieldRepository{db: db}
}

type OrderFieldRepository struct {
	db *gorm.DB
}

func (o *OrderFieldRepository) FindByOrderID(ctx context.Context, orderId uint) ([]models.OrderField, error) {
	var orderFields []models.OrderField
	err := o.db.WithContext(ctx).Where("order_id = ?", orderId).Find(&orderFields).Error
	if err != nil {
		return nil, common.WrapError(common.ErrSQLError)
	}
	return orderFields, nil
}

func (o *OrderFieldRepository) Create(ctx context.Context, tx *gorm.DB, requests []models.OrderField) error {
	err := tx.WithContext(ctx).Create(&requests).Error
	if err != nil {
		return common.WrapError(common.ErrSQLError)
	}
	return nil
}

type IOrderFieldRepository interface {
	FindByOrderID(context.Context, uint) ([]models.OrderField, error)
	Create(context.Context, *gorm.DB, []models.OrderField) error
}
