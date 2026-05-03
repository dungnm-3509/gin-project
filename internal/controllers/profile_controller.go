package controllers

import (
	"net/http"

	"github.com/chavis/sun-prj2-gin/internal/services"
	"github.com/gin-gonic/gin"
)

type ProfileController struct {
	service *services.ProfileService
}

func NewProfileController(service *services.ProfileService) *ProfileController {
	return &ProfileController{service: service}
}

// GetProfile godoc
// @Summary Get a profile
// @Description Get a profile of a user of the system. Auth is optional.
// @Tags profiles
// @Accept json
// @Produce json
// @Param username path string true "Username of the profile to get"
// @Success 200 {object} dto.ProfileResponse
// @Failure 404 {object} map[string]interface{}
// @Router /profiles/{username} [get]
func (ctrl *ProfileController) GetProfile(c *gin.Context) {
	username := c.Param("username")
	var currentUserID uint
	if id, exists := c.Get("userID"); exists {
		currentUserID = id.(uint)
	}

	res, err := ctrl.service.GetProfile(username, currentUserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"errors": gin.H{"body": []string{"Profile not found"}}})
		return
	}

	c.JSON(http.StatusOK, res)
}

// Follow godoc
// @Summary Follow a user
// @Description Follow a user by username
// @Tags profiles
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param username path string true "Username of the profile to follow"
// @Success 200 {object} dto.ProfileResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Router /profiles/{username}/follow [post]
func (ctrl *ProfileController) Follow(c *gin.Context) {
	username := c.Param("username")
	currentUserID := c.MustGet("userID").(uint)

	res, err := ctrl.service.Follow(username, currentUserID)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, res)
}

// Unfollow godoc
// @Summary Unfollow a user
// @Description Unfollow a user by username
// @Tags profiles
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param username path string true "Username of the profile to unfollow"
// @Success 200 {object} dto.ProfileResponse
// @Failure 401 {object} map[string]interface{}
// @Router /profiles/{username}/follow [delete]
func (ctrl *ProfileController) Unfollow(c *gin.Context) {
	username := c.Param("username")
	currentUserID := c.MustGet("userID").(uint)

	res, err := ctrl.service.Unfollow(username, currentUserID)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, res)
}
