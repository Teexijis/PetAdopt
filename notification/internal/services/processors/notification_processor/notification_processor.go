package notification_processor

import (
    "context"
    "github.com/Teexijis/PetAdopt/notification/internal/models"
)

type notificationService interface {
    HandleAdoptionEvent(ctx context.Context, event *models.AdoptionEvent) error
    HandleAnimalEvent(ctx context.Context, event *models.AnimalEvent) error
}

type NotificationProcessor struct {
    notificationService notificationService
}

func NewNotificationProcessor(notificationService notificationService) *NotificationProcessor {
    return &NotificationProcessor{
        notificationService: notificationService}
}