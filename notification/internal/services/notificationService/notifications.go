package notificationService

import (
    "context"
    "github.com/Teexijis/PetAdopt/notification/internal/models"
)

func (service *NotificationService) GetNotifications(ctx context.Context, userID int64) ([]*models.UserNotification, error) {
    return service.notificationStorage.GetNotificationsByUserID(ctx, userID)
}

func (service *NotificationService) GetUnreadCount(ctx context.Context, userID int64) (int64, error) {
    return service.notificationStorage.GetUnreadCount(ctx, userID)
}

func (service *NotificationService) MarkAllRead(ctx context.Context, userID int64) error {
    return service.notificationStorage.MarkAllRead(ctx, userID)
}