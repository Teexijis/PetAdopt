package adoptionService

import (
    "errors"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "gotest.tools/v3/assert"
)

func (s *AdoptionServiceSuite) TestGetUserApplicationStatsSuccess() {
    stats := &models.ApplicationStats{Total: 4, Pending: 1, Approved: 1, Rejected: 2}
    s.adoptionStorage.EXPECT().GetUserApplicationStats(s.ctx, int64(5)).Return(stats, nil)
    result, err := s.adoptionService.GetUserApplicationStats(s.ctx, 5)

    assert.NilError(s.T(), err)
    assert.DeepEqual(s.T(), result, stats)
}


func (s *AdoptionServiceSuite) TestGetUserApplicationStatsError() {
    wantErr := errors.New("ошибка получения статистики")
    s.adoptionStorage.EXPECT().GetUserApplicationStats(s.ctx, int64(5)).Return(nil, wantErr)
    result, err := s.adoptionService.GetUserApplicationStats(s.ctx, 5)

    assert.ErrorIs(s.T(), err, wantErr)
    assert.Assert(s.T(), result == nil)
}

func (s *AdoptionServiceSuite) TestGetUserApplicationStatsEmpty() {
    stats := &models.ApplicationStats{Total: 0, Pending: 0, Approved: 0, Rejected: 0}
    s.adoptionStorage.EXPECT().GetUserApplicationStats(s.ctx, int64(5)).Return(stats, nil)
    result, err := s.adoptionService.GetUserApplicationStats(s.ctx, 5)

    assert.NilError(s.T(), err)
    assert.DeepEqual(s.T(), result, stats)
}