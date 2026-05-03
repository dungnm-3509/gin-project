package controllers

import (
	"net/http"
	"strconv"

	"github.com/chavis/sun-prj2-gin/internal/dto"
	"github.com/chavis/sun-prj2-gin/internal/services"
	"github.com/gin-gonic/gin"
)

type CommentController struct {
	service *services.CommentService
}

func NewCommentController(service *services.CommentService) *CommentController {
	return &CommentController{service: service}
}

// Create godoc
// @Summary Create a comment
// @Description Create a comment for an article. Auth is required.
// @Tags comments
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param slug path string true "Slug of the article"
// @Param comment body dto.CreateCommentRequest true "Comment to create"
// @Success 201 {object} dto.CommentResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Router /articles/{slug}/comments [post]
func (ctrl *CommentController) Create(c *gin.Context) {
	slug := c.Param("slug")
	userID := c.MustGet("userID").(uint)

	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	res, err := ctrl.service.Create(slug, userID, &req)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusCreated, res)
}

func (ctrl *CommentController) List(c *gin.Context) {
	slug := c.Param("slug")
	var currentUserID uint
	if id, exists := c.Get("userID"); exists {
		currentUserID = id.(uint)
	}

	res, err := ctrl.service.List(slug, currentUserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"errors": gin.H{"body": []string{"Article not found"}}})
		return
	}

	c.JSON(http.StatusOK, res)
}

// Delete godoc
// @Summary Delete a comment
// @Description Delete a comment by ID. Auth is required.
// @Tags comments
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param slug path string true "Slug of the article"
// @Param id path int true "Comment ID"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Router /articles/{slug}/comments/{id} [delete]
func (ctrl *CommentController) Delete(c *gin.Context) {
	commentIDStr := c.Param("id")
	commentID, _ := strconv.ParseUint(commentIDStr, 10, 32)
	userID := c.MustGet("userID").(uint)

	if err := ctrl.service.Delete(uint(commentID), userID); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Comment deleted"})
}
