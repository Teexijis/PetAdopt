package consumer

import (
	"context"

	"github.com/Teexijis/PetAdopt/notification/internal/models"
)

type notificationProcessor interface {
	HandleAdoption(ctx context.Context, event *models.AdoptionEvent) error
	HandleAnimal(ctx context.Context, event *models.AnimalEvent) error
}

type NotificationConsumer struct {
	notificationProcessor notificationProcessor
	kafkaBroker           []string
	adoptionTopic     string
	animalTopic       string
}

func NewNotificationConsumer(notificationProcessor notificationProcessor, kafkaBroker []string, 
	adoptionTopic string, animalTopic string) *NotificationConsumer {
	return &NotificationConsumer{
		notificationProcessor: notificationProcessor,
		kafkaBroker: kafkaBroker,
		adoptionTopic: adoptionTopic,
		animalTopic: animalTopic}
}