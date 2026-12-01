package notificationService

import (
    "context"
    "github.com/Teexijis/PetAdopt/notification/internal/models"
)

type NotificationStorage interface {
    AddNotification(ctx context.Context, notification *models.Notification, userIDs []int64) error
    GetNotificationsByUserID(ctx context.Context, userID int64) ([]*models.UserNotification, error)
    GetUnreadCount(ctx context.Context, userID int64) (int64, error)
    MarkAllRead(ctx context.Context, userID int64) error
}

type AccountClient interface {
    GetAdminIDs(ctx context.Context) ([]int64, error)
}

type NotificationService struct {
    notificationStorage NotificationStorage
    accountClient AccountClient
}


func NewNotificationService(notificationStorage NotificationStorage, accountClient AccountClient) *NotificationService {
    return &NotificationService{
        notificationStorage: notificationStorage,
        accountClient: accountClient}
}