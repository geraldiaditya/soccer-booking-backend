package repositories

import (
	"context"
	"soccer-booking-backend/internal/payment/domain/dto"
	"soccer-booking-backend/internal/payment/domain/models"
	"soccer-booking-backend/internal/shared/common"

	"gorm.io/gorm"
)

type IPaymentHistoryRepository interface {
	Create(context.Context, *dto.PaymentHistoryRequest) error
}

func NewPaymentHistoryRepository(db *gorm.DB) IPaymentHistoryRepository {
	return &PaymentHistoryRepository{db: db}
}

type PaymentHistoryRepository struct {
	db *gorm.DB
}

func (p *PaymentHistoryRepository) Create(ctx context.Context, request *dto.PaymentHistoryRequest) error {
	paymentHistory := models.PaymentHistory{
		PaymentID: request.PaymentId,
		Status:    request.Status,
	}

	err := p.db.WithContext(ctx).Create(&paymentHistory).Error
	if err != nil {
		return common.WrapError(common.ErrSQLError)
	}
	return nil
}
