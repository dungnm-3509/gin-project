package services

import (
	"testing"

	"github.com/chavis/sun-prj2-gin/internal/dto"
	"github.com/chavis/sun-prj2-gin/internal/models"
	"github.com/chavis/sun-prj2-gin/internal/repositories"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.User{})
	return db
}

func TestUserService(t *testing.T) {
	db := setupTestDB()
	repo := repositories.NewUserRepository(db)
	service := NewUserService(repo)

	t.Run("Register User", func(t *testing.T) {
		req := &dto.RegisterRequest{}
		req.User.Username = "svcuser"
		req.User.Email = "svc@test.com"
		req.User.Password = "password123"

		res, err := service.Register(req)
		assert.NoError(t, err)
		assert.Equal(t, "svcuser", res.User.Username)
		assert.NotEmpty(t, res.User.Token)
	})

	t.Run("Login User", func(t *testing.T) {
		req := &dto.LoginRequest{}
		req.User.Email = "svc@test.com"
		req.User.Password = "password123"

		res, err := service.Login(req)
		assert.NoError(t, err)
		assert.Equal(t, "svcuser", res.User.Username)
		assert.NotEmpty(t, res.User.Token)
	})
}
