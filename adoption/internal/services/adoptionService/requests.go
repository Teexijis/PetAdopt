package adoptionService

import (
    "context"
	"log"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "github.com/pkg/errors"
)

func (service *AdoptionService) AddAdoptionRequest(ctx context.Context, request *models.AdoptionRequest) (int64, error) {
    err := service.validateRequest(request)
    if err != nil {
        return 0, err
    }

    animal, err := service.adoptionStorage.GetAnimalByID(ctx, request.AnimalID)
    if err != nil {
        return 0, err
    }
    if animal.Status != models.AnimalStatusAvailable {
        return 0, errors.New("животное уже пристроено")
    }

    requestID, err := service.adoptionStorage.AddAdoptionRequest(ctx, request)
	return requestID, err
}


func (service *AdoptionService) GetAdoptionRequestByID(ctx context.Context, id int64) (*models.AdoptionRequest, error) {
    return service.adoptionStorage.GetAdoptionRequestByID(ctx, id)
}

func (service *AdoptionService) GetRequestsByUserID(ctx context.Context, userID int64) ([]*models.AdoptionRequest, error) {
    return service.adoptionStorage.GetRequestsByUserID(ctx, userID)
}

func (service *AdoptionService) GetAllRequests(ctx context.Context) ([]*models.AdoptionRequest, error) {
    return service.adoptionStorage.GetAllRequests(ctx)
}

func (service *AdoptionService) ApproveRequest(ctx context.Context, requestID int64) error {
    animalID, err := service.adoptionStorage.ApproveRequest(ctx, requestID)
    if err != nil {
        return err
    }

    err = service.animalCache.DeleteAnimal(ctx, animalID)
    if err != nil {
        log.Printf("ошибка удаления животного %d из redis: %v", animalID, err)
    }

    return nil
}

func (service *AdoptionService) RejectRequest(ctx context.Context, requestID int64) error {
    request, err := service.adoptionStorage.GetAdoptionRequestByID(ctx, requestID)
    if err != nil {
        return err
    }

    if request.Status != models.RequestStatusPending {
        return errors.New("заявка уже рассмотрена")
    }

    err = service.adoptionStorage.UpdateRequestStatus(ctx, requestID, models.RequestStatusRejected)
	if err != nil {
		return err
	}
	return nil
}

func (service *AdoptionService) GetUserProfile(ctx context.Context, userID int64) (*models.UserProfile, error) {
    return service.accountClient.GetUserProfile(ctx, userID)
}