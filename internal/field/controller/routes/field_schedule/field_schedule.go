package routes

import (
	"github.com/gin-gonic/gin"
	"soccer-booking-backend/internal/field/controller"
	"soccer-booking-backend/internal/shared/constants"
	"soccer-booking-backend/internal/shared/middlewares"
)

func NewFieldScheduleRoute(group *gin.RouterGroup, controller controllers.IControllerRegistry, userService middlewares.IUserService) IFieldScheduleRoute {
	return &FieldScheduleRoute{
		controller:  controller,
		group:       group,
		userService: userService,
	}
}

type IFieldScheduleRoute interface {
	Run()
}

type FieldScheduleRoute struct {
	controller  controllers.IControllerRegistry
	group       *gin.RouterGroup
	userService middlewares.IUserService
}

func (f *FieldScheduleRoute) Run() {
	group := f.group.Group("/field/schedule")
	group.GET("/lists/:uuid", middlewares.AuthenticateWithoutToken(), f.controller.GetFieldSchedule().GetAllByFieldIdAndDate)
	group.PATCH("/status", middlewares.AuthenticateWithoutToken(), f.controller.GetFieldSchedule().UpdateStatus)
	group.Use(middlewares.Authenticate())
	group.GET("/pagination", middlewares.CheckRole([]string{
		constants.Admin,
		constants.Customer,
	}, f.userService),
		f.controller.GetFieldSchedule().GetAllWithPagination)
	group.GET("/:uuid", middlewares.CheckRole([]string{
		constants.Admin,
		constants.Customer,
	}, f.userService),
		f.controller.GetFieldSchedule().GetByUUID)
	group.POST("", middlewares.CheckRole([]string{
		constants.Admin,
	}, f.userService),
		f.controller.GetFieldSchedule().Create)
	group.POST("/one-month", middlewares.CheckRole([]string{
		constants.Admin,
	}, f.userService),
		f.controller.GetFieldSchedule().GenerateScheduleForOneMonth)
	group.PUT("/:uuid", middlewares.CheckRole([]string{
		constants.Admin,
	}, f.userService),
		f.controller.GetFieldSchedule().Update)
	group.DELETE("/:uuid", middlewares.CheckRole([]string{
		constants.Admin,
	}, f.userService),
		f.controller.GetFieldSchedule().Delete)

}
