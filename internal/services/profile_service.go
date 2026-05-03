package services

import (
	"github.com/chavis/sun-prj2-gin/internal/dto"
	"github.com/chavis/sun-prj2-gin/internal/repositories"
)

type ProfileService struct {
	userRepo *repositories.UserRepository
}

func NewProfileService(userRepo *repositories.UserRepository) *ProfileService {
	return &ProfileService{userRepo: userRepo}
}

func (s *ProfileService) GetProfile(username string, currentUserID uint) (*dto.ProfileResponse, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		return nil, err
	}

	res := &dto.ProfileResponse{}
	res.Profile.Username = user.Username
	if user.Bio != nil {
		res.Profile.Bio = *user.Bio
	}
	if user.Image != nil {
		res.Profile.Image = *user.Image
	}

	if currentUserID != 0 {
		res.Profile.Following = s.userRepo.IsFollowing(currentUserID, user.ID)
	}

	return res, nil
}

func (s *ProfileService) Follow(username string, currentUserID uint) (*dto.ProfileResponse, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		return nil, err
	}

	if err := s.userRepo.Follow(currentUserID, user.ID); err != nil {
		return nil, err
	}

	return s.GetProfile(username, currentUserID)
}

func (s *ProfileService) Unfollow(username string, currentUserID uint) (*dto.ProfileResponse, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		return nil, err
	}

	if err := s.userRepo.Unfollow(currentUserID, user.ID); err != nil {
		return nil, err
	}

	return s.GetProfile(username, currentUserID)
}
