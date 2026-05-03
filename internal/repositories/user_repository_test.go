package repositories

import (
	"testing"

	"github.com/chavis/sun-prj2-gin/internal/models"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() *gorm.DB {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.User{}, &models.Article{}, &models.Tag{}, &models.Comment{})
	return db
}

func TestUserRepository(t *testing.T) {
	db := setupTestDB()
	repo := NewUserRepository(db)

	t.Run("Create and Find User", func(t *testing.T) {
		user := &models.User{
			Username: "testrepo",
			Email:    "repo@test.com",
			Password: "password",
		}

		err := repo.Create(user)
		assert.NoError(t, err)
		assert.NotZero(t, user.ID)

		found, err := repo.FindByEmail("repo@test.com")
		assert.NoError(t, err)
		assert.Equal(t, "testrepo", found.Username)
	})

	t.Run("Follow and IsFollowing", func(t *testing.T) {
		u1 := &models.User{Username: "u1", Email: "u1@test.com", Password: "p"}
		u2 := &models.User{Username: "u2", Email: "u2@test.com", Password: "p"}
		repo.Create(u1)
		repo.Create(u2)

		err := repo.Follow(u1.ID, u2.ID)
		assert.NoError(t, err)

		isFollowing := repo.IsFollowing(u1.ID, u2.ID)
		assert.True(t, isFollowing)

		isFollowingOther := repo.IsFollowing(u2.ID, u1.ID)
		assert.False(t, isFollowingOther)
	})
}
