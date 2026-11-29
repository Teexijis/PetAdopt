package accountService

import (
    "context"
    "testing"
    "github.com/Teexijis/PetAdopt/account/internal/services/accountService/mocks"
    "github.com/stretchr/testify/suite"
)

type AccountServiceSuite struct {
	suite.Suite
	ctx            context.Context
	userStorage    *mocks.UserStorage
	accountService *AccountService
	adoptionClient *mocks.AdoptionClient
}


func (s *AccountServiceSuite) SetupTest() {
	s.userStorage = mocks.NewUserStorage(s.T())
	s.adoptionClient = mocks.NewAdoptionClient(s.T())
	s.ctx = context.Background()
	s.accountService = NewAccountService(s.userStorage, s.adoptionClient, 5, 150, 254, 8, 72)
}

func TestAccountServiceSuite(t *testing.T) {
	suite.Run(t, new(AccountServiceSuite))
}