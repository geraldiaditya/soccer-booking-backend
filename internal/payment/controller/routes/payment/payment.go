package routes

import (
	"github.com/gin-gonic/gin"
	controllers "soccer-booking-backend/internal/payment/controller/http"
	"soccer-booking-backend/internal/shared/constants"
	"soccer-booking-backend/internal/shared/middlewares"
)

type IPaymentRoute interface {
	Run()
}
type PaymentRoute struct {
	controller  controllers.IControllerRegistry
	userService middlewares.IUserService
	group       *gin.RouterGroup
}

func (p *PaymentRoute) Run() {
	group := p.group.Group("/payment")
	group.POST("/webhook", p.controller.GetPayment().Webhook)

	group.Use(middlewares.Authenticate())

	group.GET("", middlewares.CheckRole([]string{
		constants.Admin,
		constants.Customer,
	}, p.userService), p.controller.GetPayment().GetAllWithPagination)

	group.GET("/:uuid", middlewares.CheckRole([]string{
		constants.Admin,
		constants.Customer,
	}, p.userService), p.controller.GetPayment().GetByUUID)

	group.POST("", middlewares.CheckRole([]string{
		constants.Customer,
	}, p.userService), p.controller.GetPayment().Create)
}

func NewPaymentRoute(
	controller controllers.IControllerRegistry,
	userService middlewares.IUserService,
	group *gin.RouterGroup,
) IPaymentRoute {
	return &PaymentRoute{
		controller:  controller,
		userService: userService,
		group:       group,
	}
}
