package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/chavis/sun-prj2-gin/internal/models"
	"github.com/chavis/sun-prj2-gin/internal/repositories"
	"github.com/chavis/sun-prj2-gin/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.User{})
	return db
}

func TestUserRegistration(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := setupTestDB()
	userRepo := repositories.NewUserRepository(db)
	userService := services.NewUserService(userRepo)
	userCtrl := NewUserController(userService)

	r := gin.New()
	r.POST("/api/users", userCtrl.Register)

	t.Run("Successful Registration", func(t *testing.T) {
		body := map[string]interface{}{
			"user": map[string]string{
				"username": "testuser",
				"email":    "test@example.com",
				"password": "password123",
			},
		}
		jsonBody, _ := json.Marshal(body)
		req, _ := http.NewRequest(http.MethodPost, "/api/users", bytes.NewBuffer(jsonBody))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		
		var resp map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &resp)
		user := resp["user"].(map[string]interface{})
		assert.Equal(t, "testuser", user["username"])
		assert.Equal(t, "test@example.com", user["email"])
		assert.NotEmpty(t, user["token"])
	})
}
