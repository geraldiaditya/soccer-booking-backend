package routes

import (
	"github.com/gin-gonic/gin"
	"soccer-booking-backend/internal/order/constants"
	controllers "soccer-booking-backend/internal/order/controller/http"
	"soccer-booking-backend/internal/shared/middlewares"
)

func NewOrderRoute(group *gin.RouterGroup, userService middlewares.IUserService, controller controllers.IControllerRegistry) IOrderRoute {
	return &OrderRoute{
		controlller: controller,
		userService: userService,
		group:       group,
	}
}

type OrderRoute struct {
	controlller controllers.IControllerRegistry
	userService middlewares.IUserService
	group       *gin.RouterGroup
}

func (o *OrderRoute) Run() {
	group := o.group.Group("order")
	group.Use(middlewares.Authenticate())
	group.GET("", middlewares.CheckRole([]string{
		constants.Admin,
		constants.Customer,
	}, o.userService), o.controlller.GetOrder().GetAllWithPagination)
	group.GET("/:uuid", middlewares.CheckRole([]string{
		constants.Admin,
		constants.Customer,
	}, o.userService), o.controlller.GetOrder().GetByUUID)
	group.GET("/user", middlewares.CheckRole([]string{
		constants.Customer,
	}, o.userService), o.controlller.GetOrder().GetOrderByUserId)

	group.POST("", middlewares.CheckRole([]string{
		constants.Admin,
	}, o.userService), o.controlller.GetOrder().Create)
}

type IOrderRoute interface {
	Run()
}
