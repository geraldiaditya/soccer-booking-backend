package routes

import (
	"github.com/gin-gonic/gin"
	"soccer-booking-backend/internal/field/controller"
	"soccer-booking-backend/internal/shared/constants"
	"soccer-booking-backend/internal/shared/middlewares"
)

type ITimeRoute interface {
	Run()
}

func NewTimeRoute(group *gin.RouterGroup, controller controllers.IControllerRegistry, userService middlewares.IUserService) ITimeRoute {
	return &TimeRoute{
		controller:  controller,
		group:       group,
		userService: userService,
	}
}

type TimeRoute struct {
	controller  controllers.IControllerRegistry
	group       *gin.RouterGroup
	userService middlewares.IUserService
}

func (t *TimeRoute) Run() {
	group := t.group.Group("/time")
	group.Use(middlewares.Authenticate())
	group.GET("", middlewares.CheckRole([]string{
		constants.Admin,
	}, t.userService), t.controller.GetTime().GetAll)
	group.GET("/:uuid", middlewares.CheckRole([]string{
		constants.Admin,
	}, t.userService), t.controller.GetTime().GetByUUID)
	group.POST("", middlewares.CheckRole([]string{
		constants.Admin,
	}, t.userService), t.controller.GetTime().Create)
}
