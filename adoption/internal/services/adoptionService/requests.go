package adoptionService

import (
    "context"
	"log"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "github.com/pkg/errors"
	"github.com/google/uuid"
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
	if err != nil {
        return 0, err
    }

    event := models.AdoptionEvent{
        EventID: uuid.NewString(),
        EventType: "application.created",
        ApplicationID: requestID,
        AnimalName: animal.Name,
        UserID: request.UserID}

    err = service.eventProducer.SendEvent(ctx, service.adoptionTopic, event.EventID, event)
    if err != nil {
        log.Printf("ошибка отправки события создания заявки %d в kafka %v", requestID, err)
    }
	return requestID, nil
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
    result, err := service.adoptionStorage.ApproveRequest(ctx, requestID)
    if err != nil {
        return err
    }

    err = service.animalCache.DeleteAnimal(ctx, result.AnimalID)
    if err != nil {
        log.Printf("ошибка удаления животного %d из redis %v", result.AnimalID, err)
    }

	approvedEvent := models.AdoptionEvent{
        EventID: uuid.NewString(),
        EventType: "application.approved",
        ApplicationID: requestID,
        AnimalName: result.AnimalName,
        UserID: result.ApprovedUserID}

	err = service.eventProducer.SendEvent(ctx, service.adoptionTopic, approvedEvent.EventID, approvedEvent)
	if err != nil {
		log.Printf("ошибка отправки события одобрения заявки %d в kafka %v", requestID, err)
	}

	animalEvent := models.AnimalEvent{
        EventID: uuid.NewString(),
        EventType: "animal.adopted",
        AnimalID: result.AnimalID,
        AnimalName: result.AnimalName,
        UserIDs: result.RejectedUserIDs}

	err = service.eventProducer.SendEvent(ctx, service.animalTopic, animalEvent.EventID, animalEvent)
    if err != nil {
        log.Printf("ошибка отправки события пристройства животного %d в kafka %v", result.AnimalID, err)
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

	animal, err := service.adoptionStorage.GetAnimalByID(ctx, request.AnimalID)
    if err != nil {
        return err
    }

    err = service.adoptionStorage.UpdateRequestStatus(ctx, requestID, models.RequestStatusRejected)
	if err != nil {
		return err
	}

	event := models.AdoptionEvent{
        EventID: uuid.NewString(),
        EventType: "application.rejected",
        ApplicationID: requestID,
        AnimalName: animal.Name,
        UserID: request.UserID}

    err = service.eventProducer.SendEvent(ctx, service.adoptionTopic, event.EventID, event)
    if err != nil {
        log.Printf("ошибка отправки события отклонения заявки %d в kafka %v", requestID, err)
    }
	return nil
}

func (service *AdoptionService) GetUserProfile(ctx context.Context, userID int64) (*models.UserProfile, error) {
    return service.accountClient.GetUserProfile(ctx, userID)
}