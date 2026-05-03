package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint           `gorm:"primaryKey" json:"-"`
	CreatedAt    time.Time      `json:"-"`
	UpdatedAt    time.Time      `json:"-"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
	Username     string         `gorm:"uniqueIndex;not null" json:"username"`
	Email        string         `gorm:"uniqueIndex;not null" json:"email"`
	Password     string         `gorm:"not null" json:"-"`
	Bio          *string        `json:"bio"`
	Image        *string        `json:"image"`
	Followers    []*User        `gorm:"many2many:user_followers" json:"-"`
	Followings   []*User        `gorm:"many2many:user_followers;joinForeignKey:follower_id;joinReferences:user_id" json:"-"`
	Favorites    []*Article     `gorm:"many2many:user_favorites" json:"-"`
}

type Article struct {
	ID             uint           `gorm:"primaryKey" json:"-"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
	Slug           string         `gorm:"uniqueIndex;not null" json:"slug"`
	Title          string         `gorm:"not null" json:"title"`
	Description    string         `gorm:"not null" json:"description"`
	Body           string         `gorm:"not null" json:"body"`
	AuthorID       uint           `json:"-"`
	Author         User           `gorm:"foreignKey:AuthorID" json:"author"`
	Tags           []*Tag         `gorm:"many2many:article_tags" json:"tagList"`
	Comments       []Comment      `json:"-"`
	FavoritesCount int            `gorm:"default:0" json:"favoritesCount"`
}

type Tag struct {
	ID        uint           `gorm:"primaryKey" json:"-"`
	CreatedAt time.Time      `json:"-"`
	Name      string         `gorm:"uniqueIndex;not null" json:"name"`
	Articles  []*Article     `gorm:"many2many:article_tags" json:"-"`
}

type Comment struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Body      string         `gorm:"not null" json:"body"`
	AuthorID  uint           `json:"-"`
	Author    User           `gorm:"foreignKey:AuthorID" json:"author"`
	ArticleID uint           `json:"-"`
}
