package common

import (
	"errors"
	"fmt"
	"strings"

	"soccer-booking-backend/pkg/response"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

func init() {
	response.ErrMappingFunc = ErrMapping
}

var (
	ErrInternalServerError  = errors.New("internal server error")
	ErrSQLError             = errors.New("database server failed to execute query")
	ErrRequestValidation    = errors.New("request validation error")
	ErrUnauthorized         = errors.New("unauthorized")
	ErrForbidden            = errors.New("forbidden")
	ErrNotFound             = errors.New("data not found")
	ErrTooManyRequests      = errors.New("too many requests")
	ErrEmailAlreadyExist    = errors.New("email already exist")
	ErrUserAlreadyExist     = errors.New("user already exist")
	ErrUserNameExist        = errors.New("username already exist")
	ErrUserNotFound         = errors.New("user not found")
	ErrWrongPassword        = errors.New("wrong password")
	ErrPasswordDoesNotMatch = errors.New("password does not match")
	ErrInvalidToken         = errors.New("invalid token")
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
}

func ErrMapping(err error) bool {
	if err == nil {
		return false
	}
	for _, item := range AllErrors {
		if errors.Is(err, item) {
			return true
		}
	}
	return false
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

func WrapError(err error) error {
	logrus.Errorf("error %v", err)
	return err
}
