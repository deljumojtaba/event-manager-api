package routes

import (
	"github.com/deljumojtaba/event-manager-api/handlers"
	"github.com/deljumojtaba/event-manager-api/middleware"
	"github.com/gin-gonic/gin"
)

// RegisterEventRoutes registers event routes using an EventHandler instance.
// Pass a handler created with handlers.NewEventHandler(repo) from main.
func RegisterEventRoutes(router *gin.Engine, h *handlers.EventHandler) {
	router.GET("/events", h.GetEvents)
	router.GET("/events/:id", h.GetEventByID)
	// protect create/update/delete endpoints
	auth := middleware.AuthMiddleware()
	router.POST("/events", auth, h.CreateEvent)
	router.PUT("/events/:id", auth, h.UpdateEvent)
	router.DELETE("/events/:id", auth, h.DeleteEvent)
	router.POST("/events/:id/register", auth, h.RegisterEvent)
	router.DELETE("/events/:id/unregister", auth, h.UnregisterEvent)
	router.GET("/events/:id/attendees", h.GetEventAttendees)

}

// RegisterUserRoutes registers user-related routes using a UserHandler
func RegisterUserRoutes(router *gin.Engine, uh *handlers.UserHandler) {
	router.POST("/signup", uh.CreateUser)
	router.GET("/users/:id", uh.GetUser)
	router.PUT("/users/:id", uh.UpdateUser)
	router.DELETE("/users/:id", uh.DeleteUser)
	router.POST("/login", uh.Login)
}
