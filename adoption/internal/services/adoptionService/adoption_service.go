package adoptionService

import (
    "context"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
)

type AdoptionStorage interface {
    AddAnimal(ctx context.Context, animal *models.Animal) (int64, error)
    GetAnimals(ctx context.Context) ([]*models.Animal, error)
    GetAnimalByID(ctx context.Context, id int64) (*models.Animal, error)
    UpdateAnimal(ctx context.Context, animal *models.Animal) error
    AddAdoptionRequest(ctx context.Context, request *models.AdoptionRequest) (int64, error)
    GetAdoptionRequestByID(ctx context.Context, id int64) (*models.AdoptionRequest, error)
    GetRequestsByUserID(ctx context.Context, userID int64) ([]*models.AdoptionRequest, error)
    GetAllRequests(ctx context.Context) ([]*models.AdoptionRequest, error)
    UpdateRequestStatus(ctx context.Context, requestID int64, status string) error
    ApproveRequest(ctx context.Context, requestID int64) (*models.ApproveRequestResult, error)
    GetUserApplicationStats(ctx context.Context, userID int64) (*models.ApplicationStats, error)
}

type AccountClient interface {
    GetUserProfile(ctx context.Context, userID int64) (*models.UserProfile, error)
}

type AnimalCache interface {
    GetAnimal(ctx context.Context, id int64) (*models.Animal, error)
    SetAnimal(ctx context.Context, animal *models.Animal) error
    DeleteAnimal(ctx context.Context, id int64) error
}

type EventProducer interface {
    SendEvent(ctx context.Context, topic string, eventID string, event interface{}) error
}

type AdoptionService struct {
    adoptionStorage AdoptionStorage
	accountClient AccountClient
	animalCache AnimalCache
	eventProducer EventProducer
    adoptionTopic string
    animalTopic string
}

func NewAdoptionService(adoptionStorage AdoptionStorage, accountClient AccountClient, animalCache AnimalCache,
	eventProducer EventProducer, adoptionTopic string, animalTopic string) *AdoptionService {
    return &AdoptionService{
        adoptionStorage: adoptionStorage,
		accountClient: accountClient,
		animalCache: animalCache,
		eventProducer:   eventProducer,
        adoptionTopic:   adoptionTopic,
        animalTopic:     animalTopic}
}