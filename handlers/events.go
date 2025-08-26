package handlers

import (
	"net/http"
	"strconv"

	"github.com/deljumojtaba/event-manager-api/middleware"
	"github.com/deljumojtaba/event-manager-api/models"
	"github.com/gin-gonic/gin"
)

// EventHandler wraps the repository to handle HTTP requests
type EventHandler struct {
	repo *models.EventRepository
}

// NewEventHandler acts as the constructor
func NewEventHandler(repo *models.EventRepository) *EventHandler {
	return &EventHandler{repo: repo}
}

// GetEvents handles GET /events
func (h *EventHandler) GetEvents(c *gin.Context) {
	events, err := h.repo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch events", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"events": events})
}

// GetEventByID handles GET /events/:id
func (h *EventHandler) GetEventByID(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}

	event, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch event", "error": err.Error()})
		return
	}
	if event == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Event not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"event": event})
}

// CreateEvent handles POST /events
func (h *EventHandler) CreateEvent(c *gin.Context) {

	uid, ok := middleware.GetUserIDFromContext(c) // or utils.GetUserIDFromContext
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthenticated"})
		return
	}

	var event models.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request payload", "error": err.Error()})
		return
	}

	event.UserID = int(uid)

	// Simple validation (could use validator lib if needed)
	if event.Name == "" || event.Description == "" || event.Location == "" || event.DateTime.IsZero() {
		c.JSON(http.StatusBadRequest, gin.H{"message": "All fields are required"})
		return
	}

	if err := h.repo.Save(&event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to save event", "error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"event": event})
}

// UpdateEvent handles PUT /events/:id
func (h *EventHandler) UpdateEvent(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}

	uid, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthenticated"})
		return
	}

	existing, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch event", "error": err.Error()})
		return
	}
	if existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Event not found"})
		return
	}

	if existing.UserID != int(uid) {
		c.JSON(http.StatusForbidden, gin.H{"message": "you do not have permission to update this event", "owner_id": existing.UserID, "your_id": uid})
		return
	}

	var updatedEvent models.Event
	if err := c.ShouldBindJSON(&updatedEvent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid request payload", "error": err.Error()})
		return
	}

	// Update fields (do NOT overwrite owner)
	existing.Name = updatedEvent.Name
	existing.Description = updatedEvent.Description
	existing.Location = updatedEvent.Location
	existing.DateTime = updatedEvent.DateTime

	if err := h.repo.Update(existing); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to update event", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"event": existing})
}

// DeleteEvent handles DELETE /events/:id
func (h *EventHandler) DeleteEvent(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}

	uid, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthenticated"})
		return
	}

	event, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch event", "error": err.Error()})
		return
	}
	if event == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Event not found"})
		return
	}
	if event.UserID != int(uid) {
		c.JSON(http.StatusForbidden, gin.H{"message": "you do not have permission to delete this event"})
		return
	}

	if err := h.repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to delete event", "error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// RegisterEvent handles POST /events/:id/register
func (h *EventHandler) RegisterEvent(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}

	uid, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthenticated"})
		return
	}

	event, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch event", "error": err.Error()})
		return
	}
	if event == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Event not found"})
		return
	}

	if err := h.repo.RegisterUserForEvent(int(uid), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to attend event", "error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// UnregisterEvent handles POST /events/:id/unregister
func (h *EventHandler) UnregisterEvent(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}

	uid, ok := middleware.GetUserIDFromContext(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "unauthenticated"})
		return
	}

	event, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch event", "error": err.Error()})
		return
	}
	if event == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Event not found"})
		return
	}

	if err := h.repo.UnregisterUserFromEvent(int(uid), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to unattend event", "error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}

// GetEventAttendees handles GET /events/:id/attendees
func (h *EventHandler) GetEventAttendees(c *gin.Context) {
	id, err := parseID(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid event ID"})
		return
	}

	attendees, err := h.repo.GetEventAttendees(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to fetch event attendees", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"attendees": attendees})
}

// parseID is a helper function to parse IDs safely
func parseID(param string) (int, error) {
	id, err := strconv.Atoi(param)
	if err != nil || id <= 0 {
		return 0, err
	}
	return id, nil
}
