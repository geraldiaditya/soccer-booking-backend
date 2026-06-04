package dto

import "soccer-booking-backend/internal/order/constants"

type OrderHistoryRequest struct {
	OrderID uint
	Status  constants.OrderStatusString
}
