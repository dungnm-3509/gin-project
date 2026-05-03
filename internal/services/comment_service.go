package services

import (
	"fmt"

	"github.com/chavis/sun-prj2-gin/internal/dto"
	"github.com/chavis/sun-prj2-gin/internal/models"
	"github.com/chavis/sun-prj2-gin/internal/repositories"
)

type CommentService struct {
	commentRepo *repositories.CommentRepository
	articleRepo *repositories.ArticleRepository
	userRepo    *repositories.UserRepository
}

func NewCommentService(commentRepo *repositories.CommentRepository, articleRepo *repositories.ArticleRepository, userRepo *repositories.UserRepository) *CommentService {
	return &CommentService{commentRepo: commentRepo, articleRepo: articleRepo, userRepo: userRepo}
}

func (s *CommentService) Create(slug string, userID uint, req *dto.CreateCommentRequest) (*dto.CommentResponse, error) {
	article, err := s.articleRepo.FindBySlug(slug)
	if err != nil {
		return nil, err
	}

	comment := &models.Comment{
		Body:      req.Comment.Body,
		AuthorID:  userID,
		ArticleID: article.ID,
	}

	if err := s.commentRepo.Create(comment); err != nil {
		return nil, err
	}

	// Fetch author for response
	author, _ := s.userRepo.FindByID(userID)
	comment.Author = *author

	return s.convertToCommentResponse(comment, userID), nil
}

func (s *CommentService) List(slug string, currentUserID uint) (*dto.CommentsResponse, error) {
	article, err := s.articleRepo.FindBySlug(slug)
	if err != nil {
		return nil, err
	}

	comments, err := s.commentRepo.ListByArticleID(article.ID)
	if err != nil {
		return nil, err
	}

	var res []dto.CommentResponse
	for _, c := range comments {
		res = append(res, *s.convertToCommentResponse(&c, currentUserID))
	}

	return &dto.CommentsResponse{Comments: res}, nil
}

func (s *CommentService) Delete(commentID uint, userID uint) error {
	comment, err := s.commentRepo.FindByID(commentID)
	if err != nil {
		return err
	}

	if comment.AuthorID != userID {
		return fmt.Errorf("you are not the author of this comment")
	}

	return s.commentRepo.Delete(comment)
}

func (s *CommentService) convertToCommentResponse(c *models.Comment, currentUserID uint) *dto.CommentResponse {
	res := &dto.CommentResponse{}
	res.Comment.ID = c.ID
	res.Comment.CreatedAt = c.CreatedAt
	res.Comment.UpdatedAt = c.UpdatedAt
	res.Comment.Body = c.Body
	res.Comment.Author.Profile.Username = c.Author.Username
	if c.Author.Bio != nil {
		res.Comment.Author.Profile.Bio = *c.Author.Bio
	}
	if c.Author.Image != nil {
		res.Comment.Author.Profile.Image = *c.Author.Image
	}

	if currentUserID != 0 {
		res.Comment.Author.Profile.Following = s.userRepo.IsFollowing(currentUserID, c.Author.ID)
	}

	return res
}
