package controllers

import (
	"net/http"

	"github.com/chavis/sun-prj2-gin/internal/dto"
	"github.com/chavis/sun-prj2-gin/internal/services"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	service *services.UserService
}

func NewUserController(service *services.UserService) *UserController {
	return &UserController{service: service}
}

// Register godoc
// @Summary Register a new user
// @Description Register a new user with username, email and password
// @Tags users
// @Accept json
// @Produce json
// @Param user body dto.RegisterRequest true "User Registration Details"
// @Success 201 {object} dto.UserResponse
// @Failure 422 {object} map[string]interface{}
// @Router /users [post]
func (ctrl *UserController) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	res, err := ctrl.service.Register(&req)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusCreated, res)
}

// Login godoc
// @Summary Login an existing user
// @Description Login with email and password
// @Tags users
// @Accept json
// @Produce json
// @Param user body dto.LoginRequest true "User Login Details"
// @Success 200 {object} dto.UserResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Router /users/login [post]
func (ctrl *UserController) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	res, err := ctrl.service.Login(&req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, res)
}

// GetCurrentUser godoc
// @Summary Get current user
// @Description Get the current user who is logged in
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} dto.UserResponse
// @Failure 401 {object} map[string]interface{}
// @Router /user [get]
func (ctrl *UserController) GetCurrentUser(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	res, err := ctrl.service.GetCurrentUser(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"errors": gin.H{"body": []string{"User not found"}}})
		return
	}

	c.JSON(http.StatusOK, res)
}

// UpdateUser godoc
// @Summary Update current user
// @Description Update the current user's email, username, password, bio, or image
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param user body dto.UpdateUserRequest true "User Details to Update"
// @Success 200 {object} dto.UserResponse
// @Failure 401 {object} map[string]interface{}
// @Router /user [put]
func (ctrl *UserController) UpdateUser(c *gin.Context) {
	userID := c.MustGet("userID").(uint)

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	res, err := ctrl.service.UpdateUser(userID, &req)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, res)
}
