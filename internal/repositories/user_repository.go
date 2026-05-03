package repositories

import (
	"github.com/chavis/sun-prj2-gin/internal/models"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *models.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByUsername(username string) (*models.User, error) {
	var user models.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(id uint) (*models.User, error) {
	var user models.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Update(user *models.User) error {
	return r.db.Save(user).Error
}

func (r *UserRepository) Follow(followerID, userID uint) error {
	return r.db.Exec("INSERT INTO user_followers (follower_id, user_id) VALUES (?, ?)", followerID, userID).Error
}

func (r *UserRepository) Unfollow(followerID, userID uint) error {
	return r.db.Exec("DELETE FROM user_followers WHERE follower_id = ? AND user_id = ?", followerID, userID).Error
}

func (r *UserRepository) IsFollowing(followerID, userID uint) bool {
	var count int64
	r.db.Table("user_followers").Where("follower_id = ? AND user_id = ?", followerID, userID).Count(&count)
	return count > 0
}
