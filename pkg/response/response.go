package response

import (
	"fmt"
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	Success = "success"
	Error   = "error"
)

type Response struct {
	Status    string      `json:"status"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Token     *string     `json:"token,omitempty"`
	RequestId string      `json:"requestId,omitempty"`
}

type ParamHTTPResp struct {
	Code    int
	Err     error
	Message *string
	Gin     *gin.Context
	Data    interface{}
	Token   *string
}

// ErrMappingFunc allows pkg/response to map errors without a circular dependency on the constants/error package.
var ErrMappingFunc func(error) bool

func HttpResponse(param ParamHTTPResp) {
	requestID, _ := param.Gin.Get("request_id")
	requestIDStr := fmt.Sprintf("%v", requestID)
	if requestID == nil {
		requestIDStr = ""
	}

	if param.Err == nil {
		message := http.StatusText(param.Code)
		if message == "" {
			message = http.StatusText(http.StatusOK)
		}
		if param.Message != nil {
			message = *param.Message
		}

		param.Gin.JSON(param.Code, Response{
			Status:    Success,
			Message:   message,
			Data:      param.Data,
			Token:     param.Token,
			RequestId: requestIDStr,
		})
		return
	}

	message := "internal server error"

	if param.Message != nil {
		message = *param.Message
	} else if ErrMappingFunc != nil && ErrMappingFunc(param.Err) {
		message = param.Err.Error()
	}

	param.Gin.JSON(param.Code, Response{
		Status:    Error,
		Message:   message,
		Data:      param.Data,
		RequestId: requestIDStr,
	})
}

type PaginationParam struct {
	Count int64       `json:"count"`
	Page  int         `json:"page"`
	Limit int         `json:"limit"`
	Data  interface{} `json:"data"`
}

type PaginationResult struct {
	TotalPage    int         `json:"totalPage"`
	TotalData    int64       `json:"totalData"`
	NextPage     *int        `json:"nextPage"`
	PreviousPage *int        `json:"previousPage"`
	Page         int         `json:"page"`
	Limit        int         `json:"limit"`
	Data         interface{} `json:"data"`
}

func GeneratePagination(params PaginationParam) PaginationResult {
	if params.Limit <= 0 {
		params.Limit = 10
	}
	if params.Page <= 0 {
		params.Page = 1
	}
	totalPage := int(math.Ceil(float64(params.Count) / float64(params.Limit)))
	var (
		nextPage     int
		previousPage int
	)
	if params.Page < totalPage {
		nextPage = params.Page + 1
	}
	if params.Page > 1 {
		previousPage = params.Page - 1
	}

	var nextPagePtr *int
	var prevPagePtr *int

	if nextPage != 0 {
		nextPagePtr = &nextPage
	}
	if previousPage != 0 {
		prevPagePtr = &previousPage
	}

	result := PaginationResult{
		TotalPage:    totalPage,
		TotalData:    params.Count,
		NextPage:     nextPagePtr,
		PreviousPage: prevPagePtr,
		Page:         params.Page,
		Limit:        params.Limit,
		Data:         params.Data,
	}

	return result
}
