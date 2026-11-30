package adoptionService

import (
    "context"
    "testing"
    "github.com/Teexijis/PetAdopt/adoption/internal/services/adoptionService/mocks"
    "github.com/stretchr/testify/suite"
)

type AdoptionServiceSuite struct {
    suite.Suite
    ctx             context.Context
    adoptionStorage *mocks.AdoptionStorage
	accountClient   *mocks.AccountClient
	animalCache     *mocks.AnimalCache
	eventProducer   *mocks.EventProducer
    adoptionService *AdoptionService
}

func (s *AdoptionServiceSuite) SetupTest() {
    s.adoptionStorage = mocks.NewAdoptionStorage(s.T())
	s.accountClient = mocks.NewAccountClient(s.T())
	s.animalCache = mocks.NewAnimalCache(s.T())
	s.eventProducer = mocks.NewEventProducer(s.T())
    s.ctx = context.Background()
    s.adoptionService = NewAdoptionService(s.adoptionStorage, s.accountClient, s.animalCache, s.eventProducer, "adoption.events", "animal.events")
}

func TestAdoptionServiceSuite(t *testing.T) {
    suite.Run(t, new(AdoptionServiceSuite))
}