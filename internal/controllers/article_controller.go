package controllers

import (
	"net/http"
	"strconv"

	"github.com/chavis/sun-prj2-gin/internal/dto"
	"github.com/chavis/sun-prj2-gin/internal/services"
	"github.com/gin-gonic/gin"
)

type ArticleController struct {
	service *services.ArticleService
}

func NewArticleController(service *services.ArticleService) *ArticleController {
	return &ArticleController{service: service}
}

// Create godoc
// @Summary Create an article
// @Description Create a new article. Auth is required.
// @Tags articles
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param article body dto.CreateArticleRequest true "Article to create"
// @Success 201 {object} dto.ArticleResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Router /articles [post]
func (ctrl *ArticleController) Create(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	var req dto.CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	res, err := ctrl.service.Create(userID, &req)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusCreated, res)
}

// Get godoc
// @Summary Get an article
// @Description Get an article by slug. Auth is optional.
// @Tags articles
// @Accept json
// @Produce json
// @Param slug path string true "Slug of the article to get"
// @Success 200 {object} dto.ArticleResponse
// @Failure 404 {object} map[string]interface{}
// @Router /articles/{slug} [get]
func (ctrl *ArticleController) Get(c *gin.Context) {
	slug := c.Param("slug")
	var currentUserID uint
	if id, exists := c.Get("userID"); exists {
		currentUserID = id.(uint)
	}

	res, err := ctrl.service.GetArticle(slug, currentUserID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"errors": gin.H{"body": []string{"Article not found"}}})
		return
	}

	c.JSON(http.StatusOK, res)
}

// Update godoc
// @Summary Update an article
// @Description Update an article by slug. Auth is required.
// @Tags articles
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param slug path string true "Slug of the article to update"
// @Param article body dto.UpdateArticleRequest true "Article to update"
// @Success 200 {object} dto.ArticleResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Router /articles/{slug} [put]
func (ctrl *ArticleController) Update(c *gin.Context) {
	slug := c.Param("slug")
	userID := c.MustGet("userID").(uint)

	var req dto.UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	res, err := ctrl.service.Update(slug, userID, &req)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, res)
}

// Delete godoc
// @Summary Delete an article
// @Description Delete an article by slug. Auth is required.
// @Tags articles
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param slug path string true "Slug of the article to delete"
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Router /articles/{slug} [delete]
func (ctrl *ArticleController) Delete(c *gin.Context) {
	slug := c.Param("slug")
	userID := c.MustGet("userID").(uint)

	if err := ctrl.service.Delete(slug, userID); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Article deleted"})
}

func (ctrl *ArticleController) List(c *gin.Context) {
	tag := c.Query("tag")
	author := c.Query("author")
	favorited := c.Query("favorited")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	var currentUserID uint
	if id, exists := c.Get("userID"); exists {
		currentUserID = id.(uint)
	}

	res, err := ctrl.service.List(tag, author, favorited, limit, offset, currentUserID)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, res)
}

// Feed godoc
// @Summary Get article feed
// @Description Get articles from users the current user follows. Auth is required.
// @Tags articles
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param limit query int false "Limit" default(20)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} dto.ArticlesResponse
// @Failure 401 {object} map[string]interface{}
// @Router /articles/feed [get]
func (ctrl *ArticleController) Feed(c *gin.Context) {
	userID := c.MustGet("userID").(uint)
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	res, err := ctrl.service.Feed(userID, limit, offset)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, res)
}

func (ctrl *ArticleController) GetTags(c *gin.Context) {
	tags, err := ctrl.service.GetTags()
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tags": tags})
}

// Favorite godoc
// @Summary Favorite an article
// @Description Favorite an article by slug. Auth is required.
// @Tags articles
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param slug path string true "Slug of the article to favorite"
// @Success 200 {object} dto.ArticleResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Router /articles/{slug}/favorite [post]
func (ctrl *ArticleController) Favorite(c *gin.Context) {
	slug := c.Param("slug")
	userID := c.MustGet("userID").(uint)

	res, err := ctrl.service.Favorite(slug, userID)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, res)
}

// Unfavorite godoc
// @Summary Unfavorite an article
// @Description Unfavorite an article by slug. Auth is required.
// @Tags articles
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param slug path string true "Slug of the article to unfavorite"
// @Success 200 {object} dto.ArticleResponse
// @Failure 401 {object} map[string]interface{}
// @Failure 422 {object} map[string]interface{}
// @Router /articles/{slug}/favorite [delete]
func (ctrl *ArticleController) Unfavorite(c *gin.Context) {
	slug := c.Param("slug")
	userID := c.MustGet("userID").(uint)

	res, err := ctrl.service.Unfavorite(slug, userID)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"errors": gin.H{"body": []string{err.Error()}}})
		return
	}

	c.JSON(http.StatusOK, res)
}
