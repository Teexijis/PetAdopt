package notification_service_api

import (
    "context"
    "github.com/Teexijis/PetAdopt/notification/internal/models"
    "github.com/Teexijis/PetAdopt/notification/internal/pb/notification_api"
)

type notificationServiceInterface interface {
    GetNotifications(ctx context.Context, userID int64) ([]*models.UserNotification, error)
    GetUnreadCount(ctx context.Context, userID int64) (int64, error)
    MarkAllRead(ctx context.Context, userID int64) error
}

type NotificationServiceAPI struct {
    notification_api.UnimplementedNotificationServiceServer
    notificationService notificationServiceInterface
    jwtSecret []byte
}

func NewNotificationServiceAPI(service notificationServiceInterface, jwtSecret []byte) *NotificationServiceAPI {
    return &NotificationServiceAPI{notificationService: service, jwtSecret: jwtSecret}
}