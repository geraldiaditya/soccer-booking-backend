package common

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"soccer-booking-backend/pkg/response"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

func init() {
	response.ErrMappingFunc = ErrMapping
}

var (
	ErrInternalServerError      = errors.New("internal server error")
	ErrSQLError                 = errors.New("database server failed to execute query")
	ErrRequestValidation        = errors.New("request validation error")
	ErrUnauthorized             = errors.New("unauthorized")
	ErrForbidden                = errors.New("forbidden")
	ErrNotFound                 = errors.New("data not found")
	ErrTooManyRequests          = errors.New("too many requests")
	ErrEmailAlreadyExist        = errors.New("email already exist")
	ErrUserAlreadyExist         = errors.New("user already exist")
	ErrUserNameExist            = errors.New("username already exist")
	ErrUserNotFound             = errors.New("user not found")
	ErrWrongPassword            = errors.New("wrong password")
	ErrPasswordDoesNotMatch     = errors.New("password does not match")
	ErrInvalidToken             = errors.New("invalid token")
	ErrInvalidUploadFile        = errors.New("invalid upload file")
	ErrSizeTooBig               = errors.New("file size too big")
	ErrFieldNotFound            = errors.New("field not found")
	ErrFieldScheduleNotFound    = errors.New("field schedule not found")
	ErrFieldScheduleIsExist     = errors.New("field schedule is exist")
	ErrTimeNotFound             = errors.New("time not found")
	ErrPaymentNotFound          = errors.New("payment not found")
	ErrExpireAtInvalid          = errors.New("expired time must be greater than current time")
	ErrWebhookInvalidPayload    = errors.New("invalid payment webhook payload")
	ErrWebhookInvalidSignature  = errors.New("invalid payment webhook signature")
	ErrWebhookInvalidTransition = errors.New("invalid payment status transition")
	ErrOrderNotFound            = errors.New("order not found")
	ErrFieldAlreadyBooked       = errors.New("field schedule already booked")
	ErrUnknownPaymentStatus     = errors.New("unknown payment status")
)

var AllErrors = []error{
	ErrInternalServerError,
	ErrSQLError,
	ErrRequestValidation,
	ErrUnauthorized,
	ErrForbidden,
	ErrNotFound,
	ErrTooManyRequests,
	ErrEmailAlreadyExist,
	ErrUserAlreadyExist,
	ErrUserNameExist,
	ErrUserNotFound,
	ErrWrongPassword,
	ErrPasswordDoesNotMatch,
	ErrInvalidToken,
	ErrInvalidUploadFile,
	ErrSizeTooBig,
	ErrFieldNotFound,
	ErrFieldScheduleNotFound,
	ErrFieldScheduleIsExist,
	ErrTimeNotFound,
	ErrPaymentNotFound,
	ErrExpireAtInvalid,
	ErrWebhookInvalidPayload,
	ErrWebhookInvalidSignature,
	ErrWebhookInvalidTransition,
	ErrOrderNotFound,
	ErrFieldAlreadyBooked,
	ErrUnknownPaymentStatus,
}

func ErrMapping(err error) bool {
	if err == nil {
		return false
	}
	for _, item := range AllErrors {
		if errors.Is(err, item) || err.Error() == item.Error() {
			return true
		}
	}
	return false
}

func ErrStatusCode(err error) int {
	if err == nil {
		return http.StatusOK
	}
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		return http.StatusUnprocessableEntity
	}

	switch {
	case errors.Is(err, ErrFieldNotFound), errors.Is(err, ErrFieldScheduleNotFound), errors.Is(err, ErrTimeNotFound), errors.Is(err, ErrNotFound), errors.Is(err, ErrUserNotFound):
		return http.StatusNotFound
	case errors.Is(err, ErrFieldScheduleIsExist):
		return http.StatusConflict
	case errors.Is(err, ErrUnauthorized):
		return http.StatusUnauthorized
	case errors.Is(err, ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, ErrInternalServerError), errors.Is(err, ErrSQLError):
		return http.StatusInternalServerError
	case errors.Is(err, ErrTooManyRequests):
		return http.StatusTooManyRequests
	default:
		return http.StatusBadRequest
	}
}

type ValidationResponse struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message,omitempty"`
}

var validate = validator.New()

var ErrValidator = map[string]string{}

func ErrValidationResponse(err error) (validationResponse []ValidationResponse) {
	var fieldErrors validator.ValidationErrors

	if errors.As(err, &fieldErrors) {
		for _, err := range fieldErrors {
			switch err.Tag() {
			case "required":
				validationResponse = append(validationResponse, ValidationResponse{
					Field:   err.Field(),
					Message: fmt.Sprintf("%s is required", err.Field()),
				})
			case "email":
				validationResponse = append(validationResponse, ValidationResponse{
					Field:   err.Field(),
					Message: fmt.Sprintf("%s is not a valid email address", err.Field()),
				})
			default:
				errValidator, ok := ErrValidator[err.Tag()]
				if ok {
					count := strings.Count(errValidator, "%s")
					if count == 1 {
						validationResponse = append(validationResponse, ValidationResponse{
							Field:   err.Field(),
							Message: fmt.Sprintf(errValidator, err.Field()),
						})
					} else {
						validationResponse = append(validationResponse, ValidationResponse{
							Field:   err.Field(),
							Message: fmt.Sprintf(errValidator, err.Field(), err.Param()),
						})
					}
				} else {
					validationResponse = append(validationResponse, ValidationResponse{
						Field:   err.Field(),
						Message: fmt.Sprintf("something wrong on %s; %s", err.Field(), err.Param()),
					})
				}
			}
		}
	}

	return validationResponse
}

func ValidateStruct(req any) error {
	return validate.Struct(req)
}

func Recover() {
	if r := recover(); r != nil {
		logrus.Errorf("recovered from panic: %v", r)
	}
}

func WrapError(err error) error {
	logrus.Errorf("error %v", err)
	return err
}
