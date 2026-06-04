package routes

import (
	"github.com/gin-gonic/gin"
	"soccer-booking-backend/internal/field/controller"
	rField "soccer-booking-backend/internal/field/controller/routes/field"
	rFieldSchedule "soccer-booking-backend/internal/field/controller/routes/field_schedule"
	rTime "soccer-booking-backend/internal/field/controller/routes/time"
	"soccer-booking-backend/internal/shared/middlewares"
)

type IRegistry interface {
	Serve()
}

func NewRouteRegistry(group *gin.RouterGroup, controller controllers.IControllerRegistry, userService middlewares.IUserService) IRegistry {
	return &Registry{
		controller:  controller,
		group:       group,
		userService: userService,
	}
}

type Registry struct {
	controller  controllers.IControllerRegistry
	group       *gin.RouterGroup
	userService middlewares.IUserService
}

func (r *Registry) fieldRoute() rField.IFieldRoute {
	return rField.NewFieldRoute(r.group, r.controller, r.userService)
}

func (r *Registry) fieldScheduleRoute() rFieldSchedule.IFieldScheduleRoute {
	return rFieldSchedule.NewFieldScheduleRoute(r.group, r.controller, r.userService)
}

func (r *Registry) timeRoute() rTime.ITimeRoute {
	return rTime.NewTimeRoute(r.group, r.controller, r.userService)
}

func (r *Registry) Serve() {
	r.fieldRoute().Run()
	r.fieldScheduleRoute().Run()
	r.timeRoute().Run()
}
