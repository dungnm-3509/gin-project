package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chavis/sun-prj2-gin/internal/middlewares"
	"github.com/chavis/sun-prj2-gin/internal/models"
	"github.com/chavis/sun-prj2-gin/internal/repositories"
	"github.com/chavis/sun-prj2-gin/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestApp() (*gin.Engine, *gorm.DB) {
	gin.SetMode(gin.TestMode)
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.User{}, &models.Article{}, &models.Tag{}, &models.Comment{})

	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepo)
	userCtrl := NewUserController(userService)

	profileService := services.NewProfileService(userRepo)
	profileCtrl := NewProfileController(profileService)

	articleRepo := repositories.NewArticleRepository(db)
	articleService := services.NewArticleService(articleRepo, userRepo)
	articleCtrl := NewArticleController(articleService)

	commentRepo := repositories.NewCommentRepository(db)
	commentService := services.NewCommentService(commentRepo, articleRepo, userRepo)
	commentCtrl := NewCommentController(commentService)

	r := gin.New()
	api := r.Group("/api")
	{
		api.POST("/users", userCtrl.Register)
		api.POST("/users/login", userCtrl.Login)
		api.GET("/user", middlewares.AuthMiddleware(), userCtrl.GetCurrentUser)

		api.GET("/profiles/:username", middlewares.AuthOptionalMiddleware(), profileCtrl.GetProfile)
		api.POST("/profiles/:username/follow", middlewares.AuthMiddleware(), profileCtrl.Follow)

		api.GET("/articles", middlewares.AuthOptionalMiddleware(), articleCtrl.List)
		api.POST("/articles", middlewares.AuthMiddleware(), articleCtrl.Create)
		api.GET("/articles/:slug", middlewares.AuthOptionalMiddleware(), articleCtrl.Get)
		api.PUT("/articles/:slug", middlewares.AuthMiddleware(), articleCtrl.Update)
		api.DELETE("/articles/:slug", middlewares.AuthMiddleware(), articleCtrl.Delete)
		api.POST("/articles/:slug/favorite", middlewares.AuthMiddleware(), articleCtrl.Favorite)

		api.POST("/articles/:slug/comments", middlewares.AuthMiddleware(), commentCtrl.Create)
		api.GET("/articles/:slug/comments", middlewares.AuthOptionalMiddleware(), commentCtrl.List)
	}

	return r, db
}

func TestFullFlowIntegration(t *testing.T) {
	r, _ := setupTestApp()

	var token string
	t.Run("User Registration & Login", func(t *testing.T) {
		regBody := `{"user":{"username":"tester","email":"test@test.com","password":"password123"}}`
		req, _ := http.NewRequest(http.MethodPost, "/api/users", bytes.NewBufferString(regBody))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusCreated, w.Code)

		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		token = resp["user"].(map[string]interface{})["token"].(string)
	})

	var slug string
	t.Run("Create Article", func(t *testing.T) {
		artBody := `{"article":{"title":"Test Article","description":"Desc","body":"Body content","tagList":["test","go"]}}`
		req, _ := http.NewRequest(http.MethodPost, "/api/articles", bytes.NewBufferString(artBody))
		req.Header.Set("Authorization", "Token "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusCreated, w.Code)

		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		slug = resp["article"].(map[string]interface{})["slug"].(string)
		assert.NotEmpty(t, slug)
	})

	t.Run("Get Profile", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodGet, "/api/profiles/tester", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Favorite Article", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/articles/%s/favorite", slug), nil)
		req.Header.Set("Authorization", "Token "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("Add Comment", func(t *testing.T) {
		commBody := `{"comment":{"body":"Nice article!"}}`
		req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("/api/articles/%s/comments", slug), bytes.NewBufferString(commBody))
		req.Header.Set("Authorization", "Token "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusCreated, w.Code)
	})

	t.Run("Delete Article", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodDelete, fmt.Sprintf("/api/articles/%s", slug), nil)
		req.Header.Set("Authorization", "Token "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})
}
