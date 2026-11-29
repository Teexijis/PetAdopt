package adoption_service_api

import (
    "context"
    "github.com/Teexijis/PetAdopt/adoption/internal/pb/adoption_api"
    proto_models "github.com/Teexijis/PetAdopt/adoption/internal/pb/models"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

func (s *AdoptionServiceAPI) GetUserApplicationStats(ctx context.Context, req *adoption_api.GetUserApplicationStatsRequest) (*proto_models.ApplicationStatsModel, error) {
    userID, role, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    if role != "admin" && userID != req.GetUserId() {
        return nil, status.Error(codes.PermissionDenied, "недостаточно прав")
    }
    stats, err := s.adoptionService.GetUserApplicationStats(ctx, req.GetUserId())
    if err != nil {
        return nil, err
    }

    return &proto_models.ApplicationStatsModel{Total: stats.Total, Pending: stats.Pending, Approved: stats.Approved, Rejected: stats.Rejected}, nil
}