package notificationService

import (
    "context"
    "fmt"
    "github.com/Teexijis/PetAdopt/notification/internal/models"
    "github.com/pkg/errors"
)

func (service *NotificationService) HandleAdoptionEvent(ctx context.Context, event *models.AdoptionEvent) error {
    notification := &models.Notification{EventID: event.EventID, ApplicationID: &event.ApplicationID}

    var userIDs []int64
    switch event.EventType {
    case "application.created":
        notification.Title = "Новая заявка"
        notification.Message = fmt.Sprintf("Поступила новая заявка на животное %s", event.AnimalName)

        adminIDs, err := service.accountClient.GetAdminIDs(ctx)
        if err != nil {
            return errors.Wrap(err, "ошибка получения администраторов")
        }
        userIDs = adminIDs

    case "application.approved":
        notification.Title = "Заявка одобрена"
        notification.Message = fmt.Sprintf("Ваша заявка на животное %s одобрена", event.AnimalName)
        userIDs = []int64{event.UserID}

    case "application.rejected":
        notification.Title = "Заявка отклонена"
        notification.Message = fmt.Sprintf("Ваша заявка на животное %s отклонена", event.AnimalName)
        userIDs = []int64{event.UserID}

    default:
        return errors.New("неизвестный тип события заявки")
    }
    if len(userIDs) == 0 {
        return nil
    }

    return service.notificationStorage.AddNotification(ctx, notification, userIDs)
}

func (service *NotificationService) HandleAnimalEvent(ctx context.Context, event *models.AnimalEvent) error {
    if event.EventType != "animal.adopted" {
        return errors.New("неизвестный тип события животного")
    }

    if len(event.UserIDs) == 0 {
        return nil
    }
    notification := &models.Notification{
        EventID: event.EventID,
        Title: "Животное пристроено",
        Message: fmt.Sprintf("Животное %s передано новому владельцу. Ваша заявка отклонена", event.AnimalName)}

    return service.notificationStorage.AddNotification(ctx, notification, event.UserIDs)
}