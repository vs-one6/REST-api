package routes

import (
	"example.com/rest-api/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterEventRoutes(server *gin.Engine) {
	server.GET("/events", getEvents) //supports GET, POST, PUT,PATCH,DELETE methods
	server.POST("/events", middleware.Authenticate, createEvent)
	server.GET("/events/:id", getEvent)
	server.POST("/events/:id/register", middleware.Authenticate, registerForEvents)
	server.DELETE("/events/:id/register", middleware.Authenticate, cancelRegistration)
	server.PUT("/events/:id", middleware.Authenticate, updateEvent)
	server.DELETE("/events/:id", middleware.Authenticate, deleteEvent)
	server.POST("/signup", signup)
	server.POST("/login", login)
	server.Run(":8080") //localhost:8080
}
