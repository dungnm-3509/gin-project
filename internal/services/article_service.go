package services

import (
	"fmt"
	"time"

	"github.com/chavis/sun-prj2-gin/internal/dto"
	"github.com/chavis/sun-prj2-gin/internal/models"
	"github.com/chavis/sun-prj2-gin/internal/repositories"
	"github.com/gosimple/slug"
)

type ArticleService struct {
	articleRepo *repositories.ArticleRepository
	userRepo    *repositories.UserRepository
}

func NewArticleService(articleRepo *repositories.ArticleRepository, userRepo *repositories.UserRepository) *ArticleService {
	return &ArticleService{articleRepo: articleRepo, userRepo: userRepo}
}

func (s *ArticleService) Create(userID uint, req *dto.CreateArticleRequest) (*dto.ArticleResponse, error) {
	tags, err := s.articleRepo.FindOrCreateTags(req.Article.TagList)
	if err != nil {
		return nil, err
	}

	article := &models.Article{
		Title:       req.Article.Title,
		Description: req.Article.Description,
		Body:        req.Article.Body,
		AuthorID:    userID,
		Slug:        slug.Make(req.Article.Title) + "-" + fmt.Sprintf("%d", time.Now().Unix()),
		Tags:        tags,
	}

	if err := s.articleRepo.Create(article); err != nil {
		return nil, err
	}

	return s.GetArticle(article.Slug, userID)
}

func (s *ArticleService) GetArticle(slug string, currentUserID uint) (*dto.ArticleResponse, error) {
	article, err := s.articleRepo.FindBySlug(slug)
	if err != nil {
		return nil, err
	}

	res := s.convertToArticleResponse(article, currentUserID)
	return res, nil
}

func (s *ArticleService) Update(slugStr string, userID uint, req *dto.UpdateArticleRequest) (*dto.ArticleResponse, error) {
	article, err := s.articleRepo.FindBySlug(slugStr)
	if err != nil {
		return nil, err
	}

	if article.AuthorID != userID {
		return nil, fmt.Errorf("you are not the author of this article")
	}

	if req.Article.Title != nil {
		article.Title = *req.Article.Title
		article.Slug = slug.Make(*req.Article.Title) + "-" + fmt.Sprintf("%d", time.Now().Unix())
	}
	if req.Article.Description != nil {
		article.Description = *req.Article.Description
	}
	if req.Article.Body != nil {
		article.Body = *req.Article.Body
	}

	if err := s.articleRepo.Update(article); err != nil {
		return nil, err
	}

	return s.GetArticle(article.Slug, userID)
}

func (s *ArticleService) Delete(slugStr string, userID uint) error {
	article, err := s.articleRepo.FindBySlug(slugStr)
	if err != nil {
		return err
	}

	if article.AuthorID != userID {
		return fmt.Errorf("you are not the author of this article")
	}

	return s.articleRepo.Delete(article)
}

func (s *ArticleService) List(tag, author, favorited string, limit, offset int, currentUserID uint) (*dto.ArticlesResponse, error) {
	articles, count, err := s.articleRepo.List(tag, author, favorited, limit, offset)
	if err != nil {
		return nil, err
	}

	var res []dto.ArticleResponse
	for _, a := range articles {
		res = append(res, *s.convertToArticleResponse(&a, currentUserID))
	}

	return &dto.ArticlesResponse{Articles: res, ArticlesCount: int(count)}, nil
}

func (s *ArticleService) Feed(userID uint, limit, offset int) (*dto.ArticlesResponse, error) {
	articles, count, err := s.articleRepo.Feed(userID, limit, offset)
	if err != nil {
		return nil, err
	}

	var res []dto.ArticleResponse
	for _, a := range articles {
		res = append(res, *s.convertToArticleResponse(&a, userID))
	}

	return &dto.ArticlesResponse{Articles: res, ArticlesCount: int(count)}, nil
}

func (s *ArticleService) GetTags() ([]string, error) {
	return s.articleRepo.ListTags()
}

func (s *ArticleService) Favorite(slug string, userID uint) (*dto.ArticleResponse, error) {
	article, err := s.articleRepo.FindBySlug(slug)
	if err != nil {
		return nil, err
	}

	if !s.articleRepo.IsFavorited(userID, article.ID) {
		if err := s.articleRepo.Favorite(userID, article.ID); err != nil {
			return nil, err
		}
	}

	return s.GetArticle(slug, userID)
}

func (s *ArticleService) Unfavorite(slug string, userID uint) (*dto.ArticleResponse, error) {
	article, err := s.articleRepo.FindBySlug(slug)
	if err != nil {
		return nil, err
	}

	if s.articleRepo.IsFavorited(userID, article.ID) {
		if err := s.articleRepo.Unfavorite(userID, article.ID); err != nil {
			return nil, err
		}
	}

	return s.GetArticle(slug, userID)
}

func (s *ArticleService) convertToArticleResponse(a *models.Article, currentUserID uint) *dto.ArticleResponse {
	res := &dto.ArticleResponse{}
	res.Article.Slug = a.Slug
	res.Article.Title = a.Title
	res.Article.Description = a.Description
	res.Article.Body = a.Body
	res.Article.CreatedAt = a.CreatedAt
	res.Article.UpdatedAt = a.UpdatedAt
	res.Article.FavoritesCount = a.FavoritesCount

	for _, t := range a.Tags {
		res.Article.TagList = append(res.Article.TagList, t.Name)
	}

	res.Article.Author.Profile.Username = a.Author.Username
	if a.Author.Bio != nil {
		res.Article.Author.Profile.Bio = *a.Author.Bio
	}
	if a.Author.Image != nil {
		res.Article.Author.Profile.Image = *a.Author.Image
	}

	if currentUserID != 0 {
		res.Article.Favorited = s.articleRepo.IsFavorited(currentUserID, a.ID)
		res.Article.Author.Profile.Following = s.userRepo.IsFollowing(currentUserID, a.Author.ID)
	}

	return res
}
