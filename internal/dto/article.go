package dto

import "time"

type CreateArticleRequest struct {
	Article struct {
		Title       string   `json:"title" binding:"required"`
		Description string   `json:"description" binding:"required"`
		Body        string   `json:"body" binding:"required"`
		TagList     []string `json:"tagList"`
	} `json:"article"`
}

type UpdateArticleRequest struct {
	Article struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Body        *string `json:"body"`
	} `json:"article"`
}

type ArticleResponse struct {
	Article struct {
		Slug           string          `json:"slug"`
		Title          string          `json:"title"`
		Description    string          `json:"description"`
		Body           string          `json:"body"`
		TagList        []string        `json:"tagList"`
		CreatedAt      time.Time       `json:"createdAt"`
		UpdatedAt      time.Time       `json:"updatedAt"`
		Favorited      bool            `json:"favorited"`
		FavoritesCount int             `json:"favoritesCount"`
		Author         ProfileResponse `json:"author"`
	} `json:"article"`
}

type ArticlesResponse struct {
	Articles      []ArticleResponse `json:"articles"`
	ArticlesCount int               `json:"articlesCount"`
}
