package dto

import "time"

type CreateCommentRequest struct {
	Comment struct {
		Body string `json:"body" binding:"required"`
	} `json:"comment"`
}

type CommentResponse struct {
	Comment struct {
		ID        uint            `json:"id"`
		CreatedAt time.Time       `json:"createdAt"`
		UpdatedAt time.Time       `json:"updatedAt"`
		Body      string          `json:"body"`
		Author    ProfileResponse `json:"author"`
	} `json:"comment"`
}

type CommentsResponse struct {
	Comments []CommentResponse `json:"comments"`
}
