package bootstrap

import (
    "github.com/Teexijis/PetAdopt/notification/internal/services/notificationService"
    "github.com/Teexijis/PetAdopt/notification/internal/storage/pgstorage"
)

func InitNotificationService(storage *pgstorage.PGstorage, accountClient notificationService.AccountClient) *notificationService.NotificationService {
    return notificationService.NewNotificationService(storage, accountClient)
}