package accountService

import (
	"context"
	"errors"
	"github.com/Teexijis/PetAdopt/account/internal/models"
)

func (s *AccountService) GetProfile(ctx context.Context, userID int64) (*models.UserProfile, error) {
	user, err := s.userStorage.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, errors.New("пользователь не найден")
	}

	return &models.UserProfile{
		ID: user.ID,
		FullName: user.FullName,
		Email: user.Email,
		Phone: user.Phone,
		Role: user.Role}, nil
}

func (s *AccountService) GetProfileWithStats(ctx context.Context, userID int64) (*models.UserProfileWithStats, error) {
    profile, err := s.GetProfile(ctx, userID)
    if err != nil {
        return nil, err
    }
    stats, err := s.adoptionClient.GetUserApplicationStats(ctx, userID)
    if err != nil {
        return nil, err
    }
    return &models.UserProfileWithStats{Profile: profile, Stats: stats}, nil
}