package notification_processor

import (
    "context"
    "github.com/Teexijis/PetAdopt/notification/internal/models"
)

func (p *NotificationProcessor) HandleAdoption(ctx context.Context, event *models.AdoptionEvent) error {
    return p.notificationService.HandleAdoptionEvent(ctx, event)
}

func (p *NotificationProcessor) HandleAnimal(ctx context.Context, event *models.AnimalEvent) error {
    return p.notificationService.HandleAnimalEvent(ctx, event)
}