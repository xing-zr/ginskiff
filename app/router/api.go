package router

import (
	"github.com/gin-gonic/gin"
	"github.com/xing-zr/ginskiff/app/controllers"
)

func ApiRoute(engine *gin.Engine) {
	api := engine.Group("/api")
	example := controllers.NewExample()
	examples := api.Group("/examples")
	examples.GET("/hello", example.Hello)
	examples.GET("/echo", example.Echo)
	examples.GET("/users", example.Users)
}
