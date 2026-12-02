package notificationService

import (
    "errors"
    "github.com/Teexijis/PetAdopt/notification/internal/models"
    "github.com/stretchr/testify/assert"
)

func (s *NotificationServiceSuite) TestHandleApplicationCreatedSuccess() {
    event := &models.AdoptionEvent{
        EventID: "event1",
        EventType: "application.created",
        ApplicationID: 1,
        AnimalName: "Рекс",
        UserID: 5}

    adminIDs := []int64{1, 2}

    notification := &models.Notification{
        EventID: event.EventID,
        ApplicationID: &event.ApplicationID,
        Title: "Новая заявка",
        Message: "Поступила новая заявка на животное Рекс",
    }

    s.accountClient.EXPECT().GetAdminIDs(s.ctx).Return(adminIDs, nil)
    s.notificationStorage.EXPECT().AddNotification(s.ctx, notification, adminIDs).Return(nil)
    err := s.notificationService.HandleAdoptionEvent(s.ctx, event)

    assert.NoError(s.T(), err)
}

func (s *NotificationServiceSuite) TestHandleApplicationApprovedSuccess() {
    event := &models.AdoptionEvent{
        EventID: "event2",
        EventType: "application.approved",
        ApplicationID: 1,
        AnimalName: "Рекс",
        UserID: 5,
    }

    notification := &models.Notification{
        EventID: event.EventID,
        ApplicationID: &event.ApplicationID,
        Title: "Заявка одобрена",
        Message: "Ваша заявка на животное Рекс одобрена",
    }
    s.notificationStorage.EXPECT().AddNotification(s.ctx, notification, []int64{5}).Return(nil)
    err := s.notificationService.HandleAdoptionEvent(s.ctx, event)

    assert.NoError(s.T(), err)
}

func (s *NotificationServiceSuite) TestHandleApplicationRejectedSuccess() {
    event := &models.AdoptionEvent{
        EventID: "event3",
        EventType: "application.rejected",
        ApplicationID: 2,
        AnimalName: "Барсик",
        UserID: 6,
    }

    notification := &models.Notification{
        EventID: event.EventID,
        ApplicationID: &event.ApplicationID,
        Title: "Заявка отклонена",
        Message: "Ваша заявка на животное Барсик отклонена",
    }
    s.notificationStorage.EXPECT().AddNotification(s.ctx, notification, []int64{6}).Return(nil)
    err := s.notificationService.HandleAdoptionEvent(s.ctx, event)

    assert.NoError(s.T(), err)
}


func (s *NotificationServiceSuite) TestHandleApplicationCreatedAccountError() {
    event := &models.AdoptionEvent{
        EventID: "event4",
        EventType: "application.created",
        ApplicationID: 1,
        AnimalName: "Рекс",
        UserID: 5,
    }

    expectedErr := errors.New("Account сервс недоступен")
    s.accountClient.EXPECT().GetAdminIDs(s.ctx).Return(nil, expectedErr)
    err := s.notificationService.HandleAdoptionEvent(s.ctx, event)

    assert.ErrorIs(s.T(), err, expectedErr)
}

func (s *NotificationServiceSuite) TestHandleAdoptionEventUnknownType() {
    event := &models.AdoptionEvent{EventType: "efsfes"}
    err := s.notificationService.HandleAdoptionEvent(s.ctx, event)
    assert.Error(s.T(), err)
}


func (s *NotificationServiceSuite) TestHandleAnimalAdoptedSuccess() {
    event := &models.AnimalEvent{
        EventID: "event5",
        EventType: "animal.adopted",
        AnimalID: 1,
        AnimalName: "Рекс",
        UserIDs: []int64{5, 6, 7},
    }

    notification := &models.Notification{
        EventID: event.EventID,
        Title: "Животное пристроено",
        Message: "Животное Рекс передано новому владельцу. Ваша заявка отклонена",
    }

    s.notificationStorage.EXPECT().AddNotification(s.ctx, notification, event.UserIDs).Return(nil)
    err := s.notificationService.HandleAnimalEvent(s.ctx, event)

    assert.NoError(s.T(), err)
}


func (s *NotificationServiceSuite) TestHandleAnimalEventUnknownType() {
    event := &models.AnimalEvent{EventType: "efeaads"}
    err := s.notificationService.HandleAnimalEvent(s.ctx, event)
    assert.Error(s.T(), err)
}