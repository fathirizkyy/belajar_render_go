package routes

import (
	"golang123/controllers"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupCrudRouters() *gin.Engine {
	r := gin.Default()
	
	// Swagger route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	api := r.Group("/api")
	{
		api.POST("/crud", controllers.CreateCrud)
		api.GET("/crud", controllers.GetCruds)
	}
	return r
}