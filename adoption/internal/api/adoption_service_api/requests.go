package adoption_service_api

import (
    "context"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "github.com/Teexijis/PetAdopt/adoption/internal/pb/adoption_api"
    proto_models "github.com/Teexijis/PetAdopt/adoption/internal/pb/models"
    "github.com/samber/lo"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
    "google.golang.org/protobuf/types/known/timestamppb"
)

func (s *AdoptionServiceAPI) AddAdoptionRequest(ctx context.Context, req *adoption_api.AddAdoptionRequestRequest) (*adoption_api.AddAdoptionRequestResponse, error) {
    userID, _, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    request := mapAdoptionRequestCreate(req.GetRequest())
    request.UserID = userID
    requestID, err := s.adoptionService.AddAdoptionRequest(ctx, request)
    if err != nil {
        return nil, err
    }
    return &adoption_api.AddAdoptionRequestResponse{Id: requestID}, nil
}

func (s *AdoptionServiceAPI) GetAdoptionRequestByID(ctx context.Context, req *adoption_api.GetAdoptionRequestByIDRequest) (*adoption_api.GetAdoptionRequestByIDResponse, error) {
    userID, role, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    request, err := s.adoptionService.GetAdoptionRequestByID(ctx, req.GetId())
    if err != nil {
        return nil, err
    }
    if role != "admin" && request.UserID != userID {
        return nil, status.Error(codes.PermissionDenied, "недостаточно прав")
    }

	response := &adoption_api.GetAdoptionRequestByIDResponse{Request: mapAdoptionRequestResponse(request)}

	if role == "admin" {
        profile, err := s.adoptionService.GetUserProfile(ctx, request.UserID)
        if err != nil {
            return nil, err
        }

		response.Profile = &proto_models.UserProfileModel{FullName: profile.FullName, Email: profile.Email, Phone: profile.Phone}
	}
	return response, nil
}

func (s *AdoptionServiceAPI) GetRequestsByUserID(ctx context.Context, req *adoption_api.GetRequestsByUserIDRequest) (*adoption_api.GetRequestsResponse, error) {
    userID, _, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    requests, err := s.adoptionService.GetRequestsByUserID(ctx, userID)
    if err != nil {
        return nil, err
    }
    return &adoption_api.GetRequestsResponse{Requests: mapAdoptionRequestsResponse(requests)}, nil
}
func (s *AdoptionServiceAPI) GetAllRequests(ctx context.Context, req *adoption_api.GetAllRequestsRequest) (*adoption_api.GetRequestsResponse, error) {
    _, role, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }
    if role != "admin" {
        return nil, status.Error(codes.PermissionDenied, "недостаточно прав")
    }

    requests, err := s.adoptionService.GetAllRequests(ctx)
    if err != nil {
        return nil, err
    }
    return &adoption_api.GetRequestsResponse{Requests: mapAdoptionRequestsResponse(requests)}, nil
}

func (s *AdoptionServiceAPI) ApproveRequest(ctx context.Context, req *adoption_api.ApproveRequestRequest) (*adoption_api.ApproveRequestResponse, error) {
    _, role, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    if role != "admin" {
        return nil, status.Error(codes.PermissionDenied, "недостаточно прав")
    }

    err = s.adoptionService.ApproveRequest(ctx, req.GetId())
    if err != nil {
        return nil, err
    }
    return &adoption_api.ApproveRequestResponse{}, nil
}

func (s *AdoptionServiceAPI) RejectRequest(ctx context.Context, req *adoption_api.RejectRequestRequest) (*adoption_api.RejectRequestResponse, error) {
    _, role, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    if role != "admin" {
        return nil, status.Error(codes.PermissionDenied, "недостаточно прав")
    }

    err = s.adoptionService.RejectRequest(ctx, req.GetId())
    if err != nil {
        return nil, err
    }

    return &adoption_api.RejectRequestResponse{}, nil
}

// протобаф модель во внутреннюю модель
func mapAdoptionRequestCreate(req *proto_models.AdoptionRequestCreateModel) *models.AdoptionRequest {
    return &models.AdoptionRequest{
        AnimalID: req.AnimalId,
        ContactPhone: req.ContactPhone,
        Housing: req.Housing,
        PetExperience: req.PetExperience}
}

// наоборот
func mapAdoptionRequestResponse(req *models.AdoptionRequest) *proto_models.AdoptionRequestModel {
    return &proto_models.AdoptionRequestModel{
        Id: req.ID,
        AnimalId: req.AnimalID,
        UserId: req.UserID,
        ContactPhone: req.ContactPhone,
        Housing: req.Housing,
        PetExperience: req.PetExperience,
        Status: req.Status,
        CreatedAt: timestamppb.New(req.CreatedAt)}
}

func mapAdoptionRequestsResponse(requests []*models.AdoptionRequest) []*proto_models.AdoptionRequestModel {
    return lo.Map(requests, func(request *models.AdoptionRequest, _ int) *proto_models.AdoptionRequestModel {
        return mapAdoptionRequestResponse(request)})
}