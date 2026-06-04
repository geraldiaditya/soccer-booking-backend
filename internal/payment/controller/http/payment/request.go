package controllers

import (
	"net/http"
	"soccer-booking-backend/internal/shared/common"
	"soccer-booking-backend/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type requestBinder func(any) error

var requestValidator = validator.New()

func bindRequest(ctx *gin.Context, request any, binder requestBinder) bool {
	if err := binder(request); err != nil {
		response.HttpResponse(response.ParamHTTPResp{
			Code: http.StatusBadRequest,
			Err:  err,
			Gin:  ctx,
		})
		return false
	}
	return true
}

func bindAndValidateRequest(ctx *gin.Context, request any, binder requestBinder) bool {
	if !bindRequest(ctx, request, binder) {
		return false
	}
	if err := requestValidator.Struct(request); err != nil {
		errMessage := http.StatusText(http.StatusUnprocessableEntity)
		errResponse := common.ErrValidationResponse(err)
		response.HttpResponse(response.ParamHTTPResp{
			Err:     err,
			Code:    http.StatusUnprocessableEntity,
			Message: &errMessage,
			Data:    errResponse,
			Gin:     ctx,
		})
		return false
	}
	return true
}
