package adoption_service_api

import (
    "context"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "github.com/Teexijis/PetAdopt/adoption/internal/pb/adoption_api"
)

type adoptionServiceInterface interface {
    AddAnimal(ctx context.Context, animal *models.Animal) (int64, error)
    GetAnimals(ctx context.Context) ([]*models.Animal, error)
	GetAdoptionRequestByID(ctx context.Context, id int64) (*models.AdoptionRequest, error)
    GetAnimalByID(ctx context.Context, id int64) (*models.Animal, error)
    UpdateAnimal(ctx context.Context, animal *models.Animal) error
    AddAdoptionRequest(ctx context.Context, request *models.AdoptionRequest) (int64, error)
    GetRequestsByUserID(ctx context.Context, userID int64) ([]*models.AdoptionRequest, error)
    GetAllRequests(ctx context.Context) ([]*models.AdoptionRequest, error)
    ApproveRequest(ctx context.Context, requestID int64) error
    RejectRequest(ctx context.Context, requestID int64) error
    GetUserApplicationStats(ctx context.Context, userID int64) (*models.ApplicationStats, error)
	GetUserProfile(ctx context.Context, userID int64) (*models.UserProfile, error)
}

type AdoptionServiceAPI struct {
    adoption_api.UnimplementedAdoptionServiceServer
    adoptionService adoptionServiceInterface
    jwtSecret []byte
}

func NewAdoptionServiceAPI(service adoptionServiceInterface, jwtSecret []byte) *AdoptionServiceAPI {
    return &AdoptionServiceAPI{adoptionService: service, jwtSecret: jwtSecret}
}