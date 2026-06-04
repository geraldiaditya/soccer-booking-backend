package routes

import (
	"github.com/gin-gonic/gin"
	controllers "soccer-booking-backend/internal/payment/controller/http"
	routes "soccer-booking-backend/internal/payment/controller/routes/payment"
	"soccer-booking-backend/internal/shared/middlewares"
)

type IRouteRegistry interface {
	Serve()
}
type Registry struct {
	controller  controllers.IControllerRegistry
	group       *gin.RouterGroup
	userService middlewares.IUserService
}

func (r *Registry) Serve() {
	r.paymentRoute().Run()
}

func (r *Registry) paymentRoute() routes.IPaymentRoute {
	return routes.NewPaymentRoute(r.controller, r.userService, r.group)
}

func NewRouteRegistry(
	group *gin.RouterGroup,
	controller controllers.IControllerRegistry,
	userService middlewares.IUserService,
) IRouteRegistry {
	return &Registry{
		controller:  controller,
		group:       group,
		userService: userService,
	}
}
