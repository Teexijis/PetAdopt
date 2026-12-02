package notificationService

import (
    "context"
    "testing"
    "github.com/Teexijis/PetAdopt/notification/internal/services/notificationService/mocks"
    "github.com/stretchr/testify/suite"
)

type NotificationServiceSuite struct {
    suite.Suite
    ctx                 context.Context
    notificationStorage *mocks.NotificationStorage
    accountClient       *mocks.AccountClient
    notificationService *NotificationService
}

func (s *NotificationServiceSuite) SetupTest() {
    s.notificationStorage = mocks.NewNotificationStorage(s.T())
    s.accountClient = mocks.NewAccountClient(s.T())
    s.ctx = context.Background()
    s.notificationService = NewNotificationService(s.notificationStorage, s.accountClient)
}

func TestNotificationServiceSuite(t *testing.T) {
    suite.Run(t, new(NotificationServiceSuite))
}