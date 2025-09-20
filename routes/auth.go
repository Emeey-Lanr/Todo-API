package routes

import (
	"github.com/gin-gonic/gin"
	"gin-trial/handlers"
	"gin-trial/middleware"
)



func AuthRoutes (r *gin.Engine) {
 r.POST("/signup", middleware.CheckUsername, handlers.Signup)
 r.POST("/signin", middleware.SignInAuth, handlers.Signin )
 r.GET("/:id", handlers.Authorisation)
}