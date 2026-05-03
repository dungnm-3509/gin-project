package services

import (
	"errors"

	"github.com/chavis/sun-prj2-gin/internal/dto"
	"github.com/chavis/sun-prj2-gin/internal/models"
	"github.com/chavis/sun-prj2-gin/internal/repositories"
	"github.com/chavis/sun-prj2-gin/pkg/auth"
)

type UserService struct {
	repo *repositories.UserRepository
}

func NewUserService(repo *repositories.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) Register(req *dto.RegisterRequest) (*dto.UserResponse, error) {
	hashedPassword, err := auth.HashPassword(req.User.Password)
	if err != nil {
		return nil, err
	}

	user := &models.User{
		Username: req.User.Username,
		Email:    req.User.Email,
		Password: hashedPassword,
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}

	token, err := auth.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	res := &dto.UserResponse{}
	res.User.Email = user.Email
	res.User.Username = user.Username
	res.User.Token = token
	res.User.Bio = user.Bio
	res.User.Image = user.Image

	return res, nil
}

func (s *UserService) Login(req *dto.LoginRequest) (*dto.UserResponse, error) {
	user, err := s.repo.FindByEmail(req.User.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if !auth.CheckPassword(req.User.Password, user.Password) {
		return nil, errors.New("invalid email or password")
	}

	token, err := auth.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	res := &dto.UserResponse{}
	res.User.Email = user.Email
	res.User.Username = user.Username
	res.User.Token = token
	res.User.Bio = user.Bio
	res.User.Image = user.Image

	return res, nil
}

func (s *UserService) GetCurrentUser(userID uint) (*dto.UserResponse, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	token, err := auth.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	res := &dto.UserResponse{}
	res.User.Email = user.Email
	res.User.Username = user.Username
	res.User.Token = token
	res.User.Bio = user.Bio
	res.User.Image = user.Image

	return res, nil
}

func (s *UserService) UpdateUser(userID uint, req *dto.UpdateUserRequest) (*dto.UserResponse, error) {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	if req.User.Email != nil {
		user.Email = *req.User.Email
	}
	if req.User.Username != nil {
		user.Username = *req.User.Username
	}
	if req.User.Password != nil {
		hashed, err := auth.HashPassword(*req.User.Password)
		if err != nil {
			return nil, err
		}
		user.Password = hashed
	}
	if req.User.Bio != nil {
		user.Bio = req.User.Bio
	}
	if req.User.Image != nil {
		user.Image = req.User.Image
	}

	if err := s.repo.Update(user); err != nil {
		return nil, err
	}

	token, err := auth.GenerateToken(user.ID)
	if err != nil {
		return nil, err
	}

	res := &dto.UserResponse{}
	res.User.Email = user.Email
	res.User.Username = user.Username
	res.User.Token = token
	res.User.Bio = user.Bio
	res.User.Image = user.Image

	return res, nil
}
