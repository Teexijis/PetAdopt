package account_service_api

import (
    "context"
    "github.com/Teexijis/PetAdopt/account/internal/pb/account_api"
)

func (a *AccountServiceAPI) GetProfile(ctx context.Context, req *account_api.GetProfileRequest) (*account_api.GetProfileResponse, error) {
    userID, _, err := a.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    profile, err := a.accountService.GetProfileWithStats(ctx, userID)
    if err != nil {
        return nil, err
    }

	return &account_api.GetProfileResponse{
        Id: profile.Profile.ID,
        FullName: profile.Profile.FullName,
        Email: profile.Profile.Email,
        Phone: profile.Profile.Phone,
        Role: profile.Profile.Role,
        Stats: &account_api.ApplicationStats{
            Total: profile.Stats.Total,
            Pending: profile.Stats.Pending,
            Approved: profile.Stats.Approved,
            Rejected: profile.Stats.Rejected}}, nil
}