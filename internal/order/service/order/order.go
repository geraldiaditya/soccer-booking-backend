package services

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"gorm.io/gorm"
	fielddto "soccer-booking-backend/internal/field/domain/dto"
	"soccer-booking-backend/internal/order/constants"
	"soccer-booking-backend/internal/order/domain/dto"
	"soccer-booking-backend/internal/order/domain/models"
	repo "soccer-booking-backend/internal/order/repository"
	paymentdto "soccer-booking-backend/internal/payment/domain/dto"
	"soccer-booking-backend/internal/shared/common"
	sharedconstants "soccer-booking-backend/internal/shared/constants"
	userdto "soccer-booking-backend/internal/user/domain/dto"
	"time"
)

func NewOrderService(repository repo.IRepositoryRegistry, userService UserService, fieldService FieldScheduleService, paymentService PaymentService) IOrderService {
	return &OrderService{
		repository:     repository,
		userService:    userService,
		fieldService:   fieldService,
		paymentService: paymentService,
	}
}

type IOrderService interface {
	GetAllWithPagination(ctx context.Context, param *dto.OrderRequestParam) (*common.PaginationResult, error)
	GetByUUID(ctx context.Context, id string) (*dto.OrderResponse, error)
	GetOrderByUserID(ctx context.Context) ([]dto.OrderByUserIDResponse, error)
	Create(ctx context.Context, param *dto.OrderRequest) (*dto.OrderResponse, error)
	HandlePayment(ctx context.Context, data *dto.PaymentData) error
}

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

type OrderService struct {
	repository     repo.IRepositoryRegistry
	userService    UserService
	fieldService   FieldScheduleService
	paymentService PaymentService
}

func (o *OrderService) GetAllWithPagination(ctx context.Context, param *dto.OrderRequestParam) (*common.PaginationResult, error) {
	orders, total, err := o.repository.GetOrder().FindAllWithPagination(ctx, param)
	if err != nil {
		return nil, err
	}
	orderResult := make([]dto.OrderResponse, 0, len(orders))
	for _, order := range orders {
		resUser, err := o.userService.GetUserByUUID(ctx, order.UserID.String())
		if err != nil {
			return nil, err
		}
		orderResult = append(orderResult, dto.OrderResponse{
			UUID:      order.UUID,
			Code:      order.Code,
			UserName:  resUser.Name,
			Amount:    order.Amount,
			Status:    order.Status.GetStatusString(),
			OrderDate: order.Date,
			CreatedAt: *order.CreatedAt,
			UpdateAt:  *order.UpdatedAt,
		})
	}

	paginationParam := common.PaginationParam{
		Count: total,
		Page:  param.Page,
		Limit: param.Limit,
		Data:  orderResult,
	}
	response := common.GeneratePagination(paginationParam)
	return &response, nil
}

func (o *OrderService) GetByUUID(ctx context.Context, uuid string) (*dto.OrderResponse, error) {
	var (
		order *models.Order
		user  *userdto.UserResponse
		err   error
	)
	order, err = o.repository.GetOrder().FindByUUID(ctx, uuid)
	if err != nil {
		return nil, err
	}
	user, err = o.userService.GetUserByUUID(ctx, order.UserID.String())
	if err != nil {
		return nil, err
	}
	response := dto.OrderResponse{
		UUID:      order.UUID,
		Code:      order.Code,
		UserName:  user.Name,
		Amount:    order.Amount,
		Status:    order.Status.GetStatusString(),
		OrderDate: order.Date,
		CreatedAt: *order.CreatedAt,
		UpdateAt:  *order.UpdatedAt,
	}
	return &response, nil
}

func (o *OrderService) GetOrderByUserID(ctx context.Context) ([]dto.OrderByUserIDResponse, error) {
	userVal := ctx.Value(sharedconstants.UserLogin)
	if userVal == nil {
		return nil, common.ErrUnauthorized
	}
	user, ok := userVal.(*userdto.UserResponse)
	if !ok {
		return nil, common.ErrUnauthorized
	}

	var (
		orders []models.Order
		err    error
	)
	orders, err = o.repository.GetOrder().FindByUserID(ctx, user.UUID.String())
	if err != nil {
		return nil, err
	}
	orderLists := make([]dto.OrderByUserIDResponse, 0, len(orders))
	for _, item := range orders {
		payment, err := o.paymentService.GetByUUID(ctx, item.PaymentID.String())
		if err != nil {
			return nil, err
		}
		orderLists = append(orderLists, dto.OrderByUserIDResponse{
			Code:        item.Code,
			Amount:      common.RupiahFormat(&item.Amount),
			Status:      item.Status.GetStatusString(),
			OrderDate:   item.Date.String(),
			PaymentLink: payment.PaymentLink,
			InvoiceLink: payment.InvoiceLink,
		})
	}
	return orderLists, nil
}

func (o *OrderService) Create(ctx context.Context, param *dto.OrderRequest) (*dto.OrderResponse, error) {
	userVal := ctx.Value(sharedconstants.UserLogin)
	if userVal == nil {
		return nil, common.ErrUnauthorized
	}
	user, ok := userVal.(*userdto.UserResponse)
	if !ok {
		return nil, common.ErrUnauthorized
	}

	var (
		order               *models.Order
		txErr, err          error
		field               *fielddto.FieldScheduleResponse
		paymentResponse     *paymentdto.PaymentResponse
		orderFieldSchedules = make([]models.OrderField, 0, len(param.FieldScheduleIDs))
		totalAmount         float64
	)

	for _, fieldID := range param.FieldScheduleIDs {
		uuidParsed, parseErr := uuid.Parse(fieldID)
		if parseErr != nil {
			return nil, common.ErrRequestValidation
		}
		field, err = o.fieldService.GetByUUID(ctx, uuidParsed.String())
		if err != nil {
			return nil, err
		}

		totalAmount += float64(field.PricePerHour)
		if string(field.Status) == constants.BookedStatus.String() {
			return nil, common.ErrFieldAlreadyBooked
		}
	}
	err = o.repository.GetTx().Transaction(func(tx *gorm.DB) error {
		order, txErr = o.repository.GetOrder().Create(ctx, tx, &models.Order{
			UserID: user.UUID,
			Amount: totalAmount,
			Date:   time.Now().UTC(),
			Status: constants.Pending,
			IsPaid: false,
		})
		if txErr != nil {
			return txErr
		}
		for _, fieldID := range param.FieldScheduleIDs {
			uuidParsed, _ := uuid.Parse(fieldID)
			orderFieldSchedules = append(orderFieldSchedules, models.OrderField{
				OrderID:         order.ID,
				FieldScheduleID: uuidParsed,
			})
		}
		txErr = o.repository.GetOrderField().Create(ctx, tx, orderFieldSchedules)
		if txErr != nil {
			return txErr
		}
		txErr = o.repository.GetOrderHistory().Create(ctx, tx, &dto.OrderHistoryRequest{
			OrderID: order.ID,
			Status:  constants.Pending.GetStatusString(),
		})
		if txErr != nil {
			return txErr
		}
		expiredAt := time.Now().Add(1 * time.Hour)
		description := fmt.Sprintf("Pembayaran Sewa %s", field.FieldName)
		paymentResponse, txErr = o.paymentService.Create(ctx, &paymentdto.PaymentRequest{
			PaymentLink: "",
			OrderID:     order.UUID.String(),
			ExpiredAt:   expiredAt,
			Amount:      totalAmount,
			Description: &description,
			CustomerDetail: &paymentdto.CustomerDetail{
				Name:  user.Name,
				Email: user.Email,
				Phone: user.PhoneNumber,
			},
			ItemDetails: []paymentdto.ItemDetail{
				{
					ID:       uuid.New().String(),
					Amount:   totalAmount,
					Name:     description,
					Quantity: 1,
				},
			},
		})
		if txErr != nil {
			return txErr
		}
		txErr = o.repository.GetOrder().Update(ctx, tx, order.UUID, &models.Order{
			PaymentID: paymentResponse.UUID,
		})
		if txErr != nil {
			return txErr
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	response := dto.OrderResponse{
		UUID:        order.UUID,
		Code:        order.Code,
		Amount:      order.Amount,
		Status:      order.Status.GetStatusString(),
		OrderDate:   order.Date,
		UserName:    user.Name,
		PaymentLink: paymentResponse.PaymentLink,
		CreatedAt:   *order.CreatedAt,
		UpdateAt:    *order.UpdatedAt,
	}
	return &response, nil
}

func (o *OrderService) HandlePayment(ctx context.Context, data *dto.PaymentData) error {
	status, body, err := o.mapPaymentStatusToOrder(data)
	if err != nil {
		return err
	}

	var (
		order               *models.Order
		orderFieldSchedules []models.OrderField
		txErr               error
	)
	err = o.repository.GetTx().Transaction(func(tx *gorm.DB) error {
		txErr = o.repository.GetOrder().Update(ctx, tx, data.OrderID, body)
		if txErr != nil {
			return txErr
		}
		order, txErr = o.repository.GetOrder().FindByUUID(ctx, data.OrderID.String())
		if txErr != nil {
			return txErr
		}
		txErr = o.repository.GetOrderHistory().Create(ctx, tx, &dto.OrderHistoryRequest{
			Status:  status.GetStatusString(),
			OrderID: order.ID,
		})
		if txErr != nil {
			return txErr
		}
		if data.Status == constants.SettlementPaymentStatus {
			orderFieldSchedules, txErr = o.repository.GetOrderField().FindByOrderID(ctx, order.ID)
			if txErr != nil {
				return txErr
			}
			fieldSchedulesIDs := make([]string, 0, len(orderFieldSchedules))
			for _, item := range orderFieldSchedules {
				fieldSchedulesIDs = append(fieldSchedulesIDs, item.FieldScheduleID.String())
			}
			txErr = o.fieldService.UpdateStatus(ctx, &fielddto.UpdateStatusFieldScheduleRequest{
				FieldScheduleIDs: fieldSchedulesIDs,
			})
			if txErr != nil {
				return txErr
			}
		}
		return nil
	})
	return err
}

func (o *OrderService) mapPaymentStatusToOrder(request *dto.PaymentData) (constants.OrderStatus, *models.Order, error) {
	switch request.Status {
	case constants.SettlementPaymentStatus:
		status := constants.PaymentSuccess
		return status, &models.Order{
			IsPaid:    true,
			PaymentID: request.PaymentID,
			PaidAt:    request.PaidAt,
			Status:    status,
		}, nil
	case constants.ExpirePaymentStatus:
		status := constants.Expired
		return status, &models.Order{
			IsPaid:    false,
			PaymentID: request.PaymentID,
			Status:    status,
		}, nil
	case constants.PendingPaymentStatus:
		status := constants.PendingPayment
		return status, &models.Order{
			IsPaid:    false,
			PaymentID: request.PaymentID,
			Status:    status,
		}, nil
	default:
		return 0, nil, common.ErrUnknownPaymentStatus
	}
}
