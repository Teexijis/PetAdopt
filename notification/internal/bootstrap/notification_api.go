package bootstrap

import (
    "github.com/Teexijis/PetAdopt/notification/config"
    "github.com/Teexijis/PetAdopt/notification/internal/api/notification_service_api"
    "github.com/Teexijis/PetAdopt/notification/internal/services/notificationService"
)

func InitNotificationServiceAPI(service *notificationService.NotificationService, cfg *config.Config) *notification_service_api.NotificationServiceAPI {
    return notification_service_api.NewNotificationServiceAPI(service, []byte(cfg.JWT.Secret))
}