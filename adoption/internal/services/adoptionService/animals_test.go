package adoptionService

import (
    "errors"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "gotest.tools/v3/assert"
)

func (s *AdoptionServiceSuite) TestAddAnimalSuccess() {
    animal := &models.Animal{Name: "Барсик", Species: "Кот", AgeMonths: 12, Description: "Дружелюбный кот"}
    s.adoptionStorage.EXPECT().AddAnimal(s.ctx, animal).Return(int64(1), nil)
    animalID, err := s.adoptionService.AddAnimal(s.ctx, animal)

    assert.NilError(s.T(), err)
    assert.Equal(s.T(), animalID, int64(1))
}


func (s *AdoptionServiceSuite) TestAddAnimalValidationError() {
    animal := &models.Animal{Name: "", Species: "Кот", AgeMonths: 12}
    animalID, err := s.adoptionService.AddAnimal(s.ctx, animal)

    assert.Check(s.T(), err != nil)
    assert.Equal(s.T(), animalID, int64(0))
}

func (s *AdoptionServiceSuite) TestGetAnimalsSuccess() {
    animals := []*models.Animal{{ID: 1, Name: "Барсик", Species: "Кот"}, {ID: 2, Name: "Рекс", Species: "Собака"}}
    s.adoptionStorage.EXPECT().GetAnimals(s.ctx).Return(animals, nil)
    result, err := s.adoptionService.GetAnimals(s.ctx)

    assert.NilError(s.T(), err)
    assert.DeepEqual(s.T(), result, animals)
}

func (s *AdoptionServiceSuite) TestGetAnimalByIDSuccess() {
    animal := &models.Animal{ID: 1, Name: "Барсик", Species: "Кот"}
	s.animalCache.EXPECT().GetAnimal(s.ctx, int64(1)).Return(nil, nil)
    s.adoptionStorage.EXPECT().GetAnimalByID(s.ctx,  int64(1)).Return(animal, nil)
	s.animalCache.EXPECT().SetAnimal(s.ctx, animal).Return(nil)
    result, err := s.adoptionService.GetAnimalByID(s.ctx, 1)

    assert.NilError(s.T(), err)
    assert.DeepEqual(s.T(), result, animal)
}

func (s *AdoptionServiceSuite) TestGetAnimalByIDStorageError() {
    wantErr := errors.New("животное не найдено")
	s.animalCache.EXPECT().GetAnimal(s.ctx, int64(783)).Return(nil, nil)
    s.adoptionStorage.EXPECT().GetAnimalByID(s.ctx, int64(783)).Return(nil, wantErr)
    result, err := s.adoptionService.GetAnimalByID(s.ctx, 783)

    assert.ErrorIs(s.T(), err, wantErr)
    assert.Assert(s.T(), result == nil)
}

func (s *AdoptionServiceSuite) TestUpdateAnimalSuccess() {
    animal := &models.Animal{ID: 1, Name: "Барсик", Species: "Кот", AgeMonths: 15}
    s.adoptionStorage.EXPECT().UpdateAnimal(s.ctx, animal).Return(nil)
	s.animalCache.EXPECT().DeleteAnimal(s.ctx, animal.ID).Return(nil)
    err := s.adoptionService.UpdateAnimal(s.ctx, animal)

    assert.NilError(s.T(), err)
}

func (s *AdoptionServiceSuite) TestUpdateAnimalValidationError() {
    animal := &models.Animal{ID: 1, Name: "", Species: "Кот"}
    err := s.adoptionService.UpdateAnimal(s.ctx, animal)

    assert.Check(s.T(), err != nil)
}

func (s *AdoptionServiceSuite) TestGetAnimalByIDCache() {
    animal := &models.Animal{ID: 1, Name: "Барсик", Species: "Кот"}
    s.animalCache.EXPECT().GetAnimal(s.ctx, int64(1)).Return(animal, nil)
    result, err := s.adoptionService.GetAnimalByID(s.ctx, 1)

    assert.NilError(s.T(), err)
    assert.DeepEqual(s.T(), result, animal)
}

func (s *AdoptionServiceSuite) TestGetAnimalByIDCacheSetError() {
    animal := &models.Animal{ID: 1, Name: "Барсик", Species: "Кот"}
    wantErr := errors.New("ошибка сохранения данных в redis")
    s.animalCache.EXPECT().GetAnimal(s.ctx, int64(1)).Return(nil, nil)
    s.adoptionStorage.EXPECT().GetAnimalByID(s.ctx, int64(1)).Return(animal, nil)
    s.animalCache.EXPECT().SetAnimal(s.ctx, animal).Return(wantErr)
    result, err := s.adoptionService.GetAnimalByID(s.ctx, 1)

    assert.NilError(s.T(), err)
    assert.DeepEqual(s.T(), result, animal)
}

func (s *AdoptionServiceSuite) TestGetAnimalByIDCacheGetError() {
    animal := &models.Animal{ID: 1, Name: "Барсик", Species: "Кот"}
    wantErr := errors.New("ошибка получения данных из redis")
    s.animalCache.EXPECT().GetAnimal(s.ctx, int64(1)).Return(nil, wantErr)
    s.adoptionStorage.EXPECT().GetAnimalByID(s.ctx, int64(1)).Return(animal, nil)
    s.animalCache.EXPECT().SetAnimal(s.ctx, animal).Return(nil)
    result, err := s.adoptionService.GetAnimalByID(s.ctx, 1)

    assert.NilError(s.T(), err)
    assert.DeepEqual(s.T(), result, animal)
}