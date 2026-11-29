package accountService

import (
	"github.com/Teexijis/PetAdopt/account/internal/models"
	"gotest.tools/v3/assert"
)

func (s *AccountServiceSuite) TestGetProfileSuccess() {
	phone := "+79966418175"
	user := &models.User{ID: 17, FullName: "Катя Сидорова", Email: "sidorova@mail.com",
		Phone: &phone, PasswordHash: "486465465845646546", Role: "user"}
	s.userStorage.EXPECT().GetUserByID(s.ctx, int64(17)).Return(user, nil)
	profile, err := s.accountService.GetProfile(s.ctx, 17)

	assert.NilError(s.T(), err)
	assert.Assert(s.T(), profile != nil)
	assert.Equal(s.T(), profile.ID, int64(17))
	assert.Equal(s.T(), profile.FullName, "Катя Сидорова")
	assert.Equal(s.T(), profile.Email, "sidorova@mail.com")
	assert.Equal(s.T(), *profile.Phone, phone)
	assert.Equal(s.T(), profile.Role, "user")
}

func (s *AccountServiceSuite) TestGetProfileNotFound() {
	s.userStorage.EXPECT().GetUserByID(s.ctx, int64(999)).Return(nil, nil)
	profile, err := s.accountService.GetProfile(s.ctx, 999)
	assert.Error(s.T(), err, "пользователь не найден")
	assert.Assert(s.T(), profile == nil)
}


func (s *AccountServiceSuite) TestGetProfileWithStatsSuccess() {
    phone := "+79964568909"
    user := &models.User{ID: 17, FullName: "Катя Сидорова", Email: "sidorova@mail.com", Phone: &phone, Role: "user"}
    stats := &models.ApplicationStats{Total: 5, Pending: 2, Approved: 1, Rejected: 2}
    s.userStorage.EXPECT().GetUserByID(s.ctx, int64(17)).Return(user, nil)
    s.adoptionClient.EXPECT().GetUserApplicationStats(s.ctx, int64(17)).Return(stats, nil)
    result, err := s.accountService.GetProfileWithStats(s.ctx, 17)

    assert.NilError(s.T(), err)
    assert.Assert(s.T(), result != nil)
    assert.Assert(s.T(), result.Profile != nil)
    assert.Assert(s.T(), result.Stats != nil)
    assert.Equal(s.T(), result.Profile.ID, int64(17))
    assert.Equal(s.T(), result.Profile.FullName, "Катя Сидорова")
    assert.Equal(s.T(), result.Profile.Email, "sidorova@mail.com")
    assert.Equal(s.T(), *result.Profile.Phone, phone)
    assert.Equal(s.T(), result.Profile.Role, "user")
    assert.DeepEqual(s.T(), result.Stats, stats)
}

func (s *AccountServiceSuite) TestGetProfileWithStatsEmptyStats() {
	phone := "+79964568909"
    user := &models.User{ID: 17, FullName: "Катя Сидорова", Email: "sidorova@mail.com", Phone: &phone, Role: "user"}
    stats := &models.ApplicationStats{}
    s.userStorage.EXPECT().GetUserByID(s.ctx, int64(17)).Return(user, nil)
    s.adoptionClient.EXPECT().GetUserApplicationStats(s.ctx, int64(17)).Return(stats, nil)
    result, err := s.accountService.GetProfileWithStats(s.ctx, 17)

    assert.NilError(s.T(), err)
    assert.Assert(s.T(), result != nil)
    assert.DeepEqual(s.T(), result.Stats, stats)
}

func (s *AccountServiceSuite) TestGetProfileWithStatsNotFound() {
    s.userStorage.EXPECT().GetUserByID(s.ctx, int64(31)).Return(nil, nil)
    result, err := s.accountService.GetProfileWithStats(s.ctx, 31)
    assert.Error(s.T(), err, "пользователь не найден")
    assert.Assert(s.T(), result == nil)
}
