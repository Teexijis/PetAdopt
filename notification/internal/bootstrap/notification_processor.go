package bootstrap

import (
    "github.com/Teexijis/PetAdopt/notification/internal/services/notificationService"
    "github.com/Teexijis/PetAdopt/notification/internal/services/processors/notification_processor"
)

func InitNotificationProcessor(service *notificationService.NotificationService) *notification_processor.NotificationProcessor {
    return notification_processor.NewNotificationProcessor(service)
}