package notificationService

import (
    "github.com/stretchr/testify/assert"
    "github.com/Teexijis/PetAdopt/notification/internal/models"
)

func (s *NotificationServiceSuite) TestGetNotificationsSuccess() {
    notifications := []*models.UserNotification{
        {ID: 1, Title: "Новая заявка", Message: "Поступила новая заявка", IsRead: false},
        {ID: 2, Title: "Заявка одобрена", Message: "Ваша заявка на животное Луна одобрена", IsRead: true},
    }
    s.notificationStorage.EXPECT().GetNotificationsByUserID(s.ctx, int64(1)).Return(notifications, nil)
    result, err := s.notificationService.GetNotifications(s.ctx, 1)

    assert.NoError(s.T(), err)
    assert.Equal(s.T(), notifications, result)
}

func (s *NotificationServiceSuite) TestGetNotificationsEmpty() {
    notifications := []*models.UserNotification{}
    s.notificationStorage.EXPECT().GetNotificationsByUserID(s.ctx, int64(1)).Return(notifications, nil)
    result, err := s.notificationService.GetNotifications(s.ctx, 1)

    assert.NoError(s.T(), err)
    assert.Empty(s.T(), result)
}

func (s *NotificationServiceSuite) TestGetUnreadCountSuccess() {
    s.notificationStorage.EXPECT().GetUnreadCount(s.ctx, int64(1)).Return(int64(5), nil)
    result, err := s.notificationService.GetUnreadCount(s.ctx, 1)

    assert.NoError(s.T(), err)
    assert.Equal(s.T(), int64(5), result)
}

func (s *NotificationServiceSuite) TestGetUnreadCountZero() {
    s.notificationStorage.EXPECT().GetUnreadCount(s.ctx, int64(1)).Return(int64(0), nil)
    result, err := s.notificationService.GetUnreadCount(s.ctx, 1)

    assert.NoError(s.T(), err)
    assert.Equal(s.T(), int64(0), result)
}

func (s *NotificationServiceSuite) TestMarkAllReadSuccess() {
    s.notificationStorage.EXPECT().MarkAllRead(s.ctx, int64(1)).Return(nil)
    err := s.notificationService.MarkAllRead(s.ctx, 1)

    assert.NoError(s.T(), err)
}