package dto

import "soccer-booking-backend/internal/shared/constants"

type PaymentHistoryRequest struct {
	PaymentId uint                          `json:"paymentID"`
	Status    constants.PaymentStatusString `json:"status"`
}
