package handlers

import (
	"net/http"
	"strconv"

	"github.com/deljumojtaba/event-manager-api/models"
	"github.com/deljumojtaba/event-manager-api/utils"
	"github.com/gin-gonic/gin"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	repo *models.UserRepository
}

// NewUserHandler constructs a UserHandler
func NewUserHandler(repo *models.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

// CreateUser handles POST /users
func (h *UserHandler) CreateUser(c *gin.Context) {
	var u models.User
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid payload", "error": err.Error()})
		return
	}
	if u.Email == "" || u.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "email and password required"})
		return
	}
	if !utils.IsValidEmail(u.Email) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid email format"})
		return
	}
	// check unique email
	if existing, _ := h.repo.GetUserByEmail(u.Email); existing != nil {
		c.JSON(http.StatusConflict, gin.H{"message": "email already registered"})
		return
	}

	// hash password before storing
	hashed, err := utils.HashPassword(u.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to process password"})
		return
	}
	u.Password = hashed

	if err := h.repo.CreateUser(&u); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to create user", "error": err.Error()})
		return
	}
	u.Password = "" // don't return password
	c.JSON(http.StatusCreated, gin.H{"user": u})
}

// GetUser handles GET /users/:id
func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}
	u, err := h.repo.GetUserByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch user", "error": err.Error()})
		return
	}
	if u == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}
	u.Password = ""
	c.JSON(http.StatusOK, gin.H{"user": u})
}

// UpdateUser handles PUT /users/:id
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}
	// fetch existing to preserve password if omitted
	existing, err := h.repo.GetUserByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch user", "error": err.Error()})
		return
	}
	if existing == nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "user not found"})
		return
	}

	var u models.User
	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid payload", "error": err.Error()})
		return
	}

	if u.Email != "" && !utils.IsValidEmail(u.Email) {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid email format"})
		return
	}

	// if password omitted, keep existing hashed password
	if u.Password == "" {
		u.Password = existing.Password
	} else {
		hashed, err := utils.HashPassword(u.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to process password"})
			return
		}
		u.Password = hashed
	}

	u.ID = id
	if err := h.repo.UpdateUser(&u); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to update user", "error": err.Error()})
		return
	}
	u.Password = ""
	c.JSON(http.StatusOK, gin.H{"user": u})
}

// DeleteUser handles DELETE /users/:id
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id"})
		return
	}
	if err := h.repo.DeleteUser(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to delete user", "error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *UserHandler) Login(c *gin.Context) {
	var creds models.UserCredentials
	if err := c.ShouldBindJSON(&creds); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid payload", "error": err.Error()})
		return
	}
	if creds.Email == "" || creds.Password == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "email and password required"})
		return
	}

	user, err := h.repo.GetUserByEmail(creds.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to fetch user", "error": err.Error()})
		return
	}
	if user == nil || !utils.CheckPasswordHash(user.Password, creds.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "invalid email or password"})
		return
	}
	// Generate JWT token
	token, err := utils.GenerateJWT(uint(user.ID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "failed to generate token", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token})
}
