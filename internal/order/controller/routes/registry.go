package routes

import (
	"github.com/gin-gonic/gin"
	controllers "soccer-booking-backend/internal/order/controller/http"
	routes "soccer-booking-backend/internal/order/controller/routes/order"
	"soccer-booking-backend/internal/shared/middlewares"
)

type IRouteRegistry interface {
	Serve()
}

func NewRouteRegistry(group *gin.RouterGroup, controller controllers.IControllerRegistry, userService middlewares.IUserService) IRouteRegistry {
	return &Registry{
		controlller: controller,
		userService: userService,
		group:       group,
	}
}

type Registry struct {
	controlller controllers.IControllerRegistry
	userService middlewares.IUserService
	group       *gin.RouterGroup
}

func (r *Registry) Serve() {
	r.orderRoute().Run()
}

func (r *Registry) orderRoute() routes.IOrderRoute {
	return routes.NewOrderRoute(r.group, r.userService, r.controlller)
}
