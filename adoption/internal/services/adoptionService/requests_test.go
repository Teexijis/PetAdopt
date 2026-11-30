package adoptionService

import (
    "errors"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "gotest.tools/v3/assert"
	"github.com/stretchr/testify/mock"
)

func (s *AdoptionServiceSuite) TestAddAdoptionRequestSuccess() {
    request := &models.AdoptionRequest{AnimalID: 1, UserID: 5, ContactPhone: "+79966427470", Housing: "Квартира", PetExperience: "Есть опыт"}
    animal := &models.Animal{ID: 1, Name: "Rex", Status: models.AnimalStatusAvailable}
    s.adoptionStorage.EXPECT().GetAnimalByID(s.ctx, int64(1)).Return(animal, nil)
    s.adoptionStorage.EXPECT().AddAdoptionRequest(s.ctx, request).Return(int64(7), nil)
	s.eventProducer.EXPECT().SendEvent(s.ctx, "adoption.events", mock.Anything, mock.Anything).Return(nil)
    requestID, err := s.adoptionService.AddAdoptionRequest(s.ctx, request)

    assert.NilError(s.T(), err)
    assert.Equal(s.T(), requestID, int64(7))
}

func (s *AdoptionServiceSuite) TestAddAdoptionRequestValidationError() {
    request := &models.AdoptionRequest{AnimalID: 1, UserID: 5, ContactPhone: "efde", Housing: "Квартира", PetExperience: "Есть опыт"}
    requestID, err := s.adoptionService.AddAdoptionRequest(s.ctx, request)

    assert.Check(s.T(), err != nil)
    assert.Equal(s.T(), requestID, int64(0))
}

func (s *AdoptionServiceSuite) TestAddAdoptionRequestAnimalNotFound() {
    request := &models.AdoptionRequest{AnimalID: 345, UserID: 5, ContactPhone: "+79966427470", Housing: "Квартира", PetExperience: "Есть опыт"}
    wantErr := errors.New("животное не найдено")
    s.adoptionStorage.EXPECT().GetAnimalByID(s.ctx, int64(345)).Return(nil, wantErr)
    requestID, err := s.adoptionService.AddAdoptionRequest(s.ctx, request)

    assert.ErrorIs(s.T(), err, wantErr)
    assert.Equal(s.T(), requestID, int64(0))
}

func (s *AdoptionServiceSuite) TestAddAdoptionRequestAnimalAdopted() {
    request := &models.AdoptionRequest{AnimalID: 1, UserID: 5, ContactPhone: "+79966427470", Housing: "Квартира", PetExperience: "Есть опыт"}
    animal := &models.Animal{ID: 1, Status: models.AnimalStatusAdopted}
    s.adoptionStorage.EXPECT().GetAnimalByID(s.ctx, int64(1)).Return(animal, nil)
    requestID, err := s.adoptionService.AddAdoptionRequest(s.ctx, request)

    assert.Check(s.T(), err != nil)
    assert.Equal(s.T(), requestID, int64(0))
}

func (s *AdoptionServiceSuite) TestGetAdoptionRequestByIDSuccess() {
    request := &models.AdoptionRequest{ID: 55, AnimalID: 1, UserID: 5, Status: models.RequestStatusPending}
    s.adoptionStorage.EXPECT().GetAdoptionRequestByID(s.ctx, int64(55)).Return(request, nil)
    result, err := s.adoptionService.GetAdoptionRequestByID(s.ctx, 55)

    assert.NilError(s.T(), err)
    assert.DeepEqual(s.T(), result, request)
}

func (s *AdoptionServiceSuite) TestGetAdoptionRequestByIDError() {
    wantErr := errors.New("заявка не найдена")
    s.adoptionStorage.EXPECT().GetAdoptionRequestByID(s.ctx, int64(33)).Return(nil, wantErr)
    result, err := s.adoptionService.GetAdoptionRequestByID(s.ctx, 33)

    assert.ErrorIs(s.T(), err, wantErr)
    assert.Assert(s.T(), result == nil)
}

func (s *AdoptionServiceSuite) TestGetAllRequestsSuccess() {
    requests := []*models.AdoptionRequest{{ID: 1, UserID: 5}, {ID: 2, UserID: 6}}
    s.adoptionStorage.EXPECT().GetAllRequests(s.ctx).Return(requests, nil)
    result, err := s.adoptionService.GetAllRequests(s.ctx)

    assert.NilError(s.T(), err)
    assert.DeepEqual(s.T(), result, requests)
}

func (s *AdoptionServiceSuite) TestApproveRequestSuccess() {
	result := &models.ApproveRequestResult{AnimalID: 1, AnimalName: "Rex", ApprovedUserID: 5, RejectedUserIDs: []int64{7, 8}}
    s.adoptionStorage.EXPECT().ApproveRequest(s.ctx, int64(10)).Return(result, nil)
	s.animalCache.EXPECT().DeleteAnimal(s.ctx, int64(1)).Return(nil)
	s.eventProducer.EXPECT().SendEvent(s.ctx, "adoption.events", mock.Anything, mock.Anything).Return(nil)
    s.eventProducer.EXPECT().SendEvent(s.ctx, "animal.events", mock.Anything, mock.Anything).Return(nil)
    err := s.adoptionService.ApproveRequest(s.ctx, 10)

    assert.NilError(s.T(), err)
}

func (s *AdoptionServiceSuite) TestApproveRequestError() {
    wantErr := errors.New("животное недоступно")
    s.adoptionStorage.EXPECT().ApproveRequest(s.ctx, int64(88)).Return(nil, wantErr)
	err := s.adoptionService.ApproveRequest(s.ctx, 88)

    assert.ErrorIs(s.T(), err, wantErr)
}

func (s *AdoptionServiceSuite) TestRejectRequestSuccess() {
    request := &models.AdoptionRequest{ID: 10, AnimalID: 1, UserID: 5, Status: models.RequestStatusPending}
	animal := &models.Animal{ID: 1, Name: "Rex", Status: models.AnimalStatusAvailable}
    s.adoptionStorage.EXPECT().GetAdoptionRequestByID(s.ctx, int64(10)).Return(request, nil)
    s.adoptionStorage.EXPECT().GetAnimalByID(s.ctx, int64(1)).Return(animal, nil)
    s.adoptionStorage.EXPECT().UpdateRequestStatus(s.ctx, int64(10), models.RequestStatusRejected).Return(nil)
	s.eventProducer.EXPECT().SendEvent(s.ctx, "adoption.events", mock.Anything, mock.Anything).Return(nil)
    err := s.adoptionService.RejectRequest(s.ctx, 10)

    assert.NilError(s.T(), err)
}

func (s *AdoptionServiceSuite) TestRejectRequestNotFound() {
    wantErr := errors.New("заявка не найдена")
    s.adoptionStorage.EXPECT().GetAdoptionRequestByID(s.ctx, int64(88)).Return(nil, wantErr)
    err := s.adoptionService.RejectRequest(s.ctx, 88)

    assert.ErrorIs(s.T(), err, wantErr)
}

func (s *AdoptionServiceSuite) TestRejectRequestAlreadyApproved() {
    request := &models.AdoptionRequest{ID: 2, Status: models.RequestStatusApproved}
    s.adoptionStorage.EXPECT().GetAdoptionRequestByID(s.ctx, int64(2)).Return(request, nil)
    err := s.adoptionService.RejectRequest(s.ctx, 2)

    assert.Check(s.T(), err != nil)
}

func (s *AdoptionServiceSuite) TestRejectRequestAlreadyRejected() {
    request := &models.AdoptionRequest{ID: 2, Status: models.RequestStatusRejected}
    s.adoptionStorage.EXPECT().GetAdoptionRequestByID(s.ctx, int64(2)).Return(request, nil)
    err := s.adoptionService.RejectRequest(s.ctx, 2)

    assert.Check(s.T(), err != nil)
}


func (s *AdoptionServiceSuite) TestGetUserProfileSuccess() {
    phone := "+79999576235"
    profile := &models.UserProfile{FullName: "Катя Сидорова", Email: "sidorova@mail.com", Phone: &phone}
    s.accountClient.EXPECT().GetUserProfile(s.ctx, int64(1)).Return(profile, nil)
    result, err := s.adoptionService.GetUserProfile(s.ctx, int64(1))
    assert.NilError(s.T(), err)
    assert.DeepEqual(s.T(), result, profile)
}

func (s *AdoptionServiceSuite) TestGetUserProfileWithoutPhone() {
    profile := &models.UserProfile{FullName: "Катя Сидорова", Email: "sidorova@mail.com", Phone: nil}
    s.accountClient.EXPECT().GetUserProfile(s.ctx, int64(1)).Return(profile, nil)
    result, err := s.adoptionService.GetUserProfile(s.ctx, int64(1))

    assert.NilError(s.T(), err)
    assert.DeepEqual(s.T(), result, profile)
}

func (s *AdoptionServiceSuite) TestAddAdoptionRequestKafkaError() {
    request := &models.AdoptionRequest{AnimalID: 1, UserID: 5, ContactPhone: "+79966427470", Housing: "Квартира", PetExperience: "Есть опыт"}
    animal := &models.Animal{ID: 1, Name: "Rex", Status: models.AnimalStatusAvailable}
    wantErr := errors.New("kafka недоступна")
    s.adoptionStorage.EXPECT().GetAnimalByID(s.ctx, int64(1)).Return(animal, nil)
    s.adoptionStorage.EXPECT().AddAdoptionRequest(s.ctx, request).Return(int64(7), nil)
    s.eventProducer.EXPECT().SendEvent(s.ctx, "adoption.events", mock.Anything, mock.Anything).Return(wantErr)
    requestID, err := s.adoptionService.AddAdoptionRequest(s.ctx, request)

    assert.NilError(s.T(), err)
    assert.Equal(s.T(), requestID, int64(7))
}