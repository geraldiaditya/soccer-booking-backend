package routes

import (
	"github.com/gin-gonic/gin"
	"soccer-booking-backend/internal/field/controller"
	"soccer-booking-backend/internal/shared/constants"
	"soccer-booking-backend/internal/shared/middlewares"
)

func NewFieldRoute(group *gin.RouterGroup, controller controllers.IControllerRegistry, userService middlewares.IUserService) IFieldRoute {
	return &FieldRoute{
		controller:  controller,
		group:       group,
		userService: userService,
	}
}

type IFieldRoute interface {
	Run()
}

type FieldRoute struct {
	controller  controllers.IControllerRegistry
	group       *gin.RouterGroup
	userService middlewares.IUserService
}

func (f *FieldRoute) Run() {
	group := f.group.Group("/field")
	group.GET("", middlewares.AuthenticateWithoutToken(), f.controller.GetField().GetAllWithoutPagination)
	group.GET("/:uuid", middlewares.AuthenticateWithoutToken(), f.controller.GetField().GetByUUID)
	group.Use(middlewares.Authenticate())
	group.GET("/pagination", middlewares.CheckRole([]string{
		constants.Admin,
		constants.Customer,
	}, f.userService),
		f.controller.GetField().GetAllWithPagination)
	group.POST("", middlewares.CheckRole([]string{
		constants.Admin,
	}, f.userService),
		f.controller.GetField().Create)
	group.PUT("/:uuid", middlewares.CheckRole([]string{
		constants.Admin,
	}, f.userService),
		f.controller.GetField().Update)
	group.DELETE("/:uuid", middlewares.CheckRole([]string{
		constants.Admin,
	}, f.userService),
		f.controller.GetField().Delete)

}
