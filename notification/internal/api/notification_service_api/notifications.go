package notification_service_api

import (
    "context"
    "github.com/Teexijis/PetAdopt/notification/internal/models"
    "github.com/Teexijis/PetAdopt/notification/internal/pb/notification_api"
    "github.com/samber/lo"
    "google.golang.org/protobuf/types/known/timestamppb"
)

func (s *NotificationServiceAPI) GetNotifications(ctx context.Context, req *notification_api.GetNotificationsRequest) (*notification_api.GetNotificationsResponse, error) {
    userID, _, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    notifications, err := s.notificationService.GetNotifications(ctx, userID)
    if err != nil {
        return nil, err
    }
    return &notification_api.GetNotificationsResponse{Notifications: mapNotificationsResponse(notifications)}, nil
}

func (s *NotificationServiceAPI) GetUnreadCount(ctx context.Context, req *notification_api.GetUnreadCountRequest) (*notification_api.GetUnreadCountResponse, error) {
    userID, _, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    count, err := s.notificationService.GetUnreadCount(ctx, userID)
    if err != nil {
        return nil, err
    }

    return &notification_api.GetUnreadCountResponse{Count: count}, nil
}

func (s *NotificationServiceAPI) MarkAllRead(ctx context.Context, req *notification_api.MarkAllReadRequest) (*notification_api.MarkAllReadResponse, error) {
    userID, _, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    err = s.notificationService.MarkAllRead(ctx, userID)
    if err != nil {
        return nil, err
    }

    return &notification_api.MarkAllReadResponse{}, nil
}

func mapNotificationResponse(notification *models.UserNotification) *notification_api.UserNotification {
    return &notification_api.UserNotification{
        Id: notification.ID,
        ApplicationId: notification.ApplicationID,
        Title: notification.Title,
        Message: notification.Message,
        CreatedAt: timestamppb.New(notification.CreatedAt),
        IsRead: notification.IsRead}
}

func mapNotificationsResponse(notifications []*models.UserNotification) []*notification_api.UserNotification {
    return lo.Map(notifications, func(notification *models.UserNotification, _ int) *notification_api.UserNotification {
        return mapNotificationResponse(notification)})
}