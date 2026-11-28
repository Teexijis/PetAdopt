package adoptionService

import (
    "strings"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "gotest.tools/v3/assert"
)

func (s *AdoptionServiceSuite) TestValidateAnimalSuccess() {
    animal := &models.Animal{Name: "Барсик", Species: "Кот", AgeMonths: 11, Description: "Дружелюбный кот"}
    err := s.adoptionService.validateAnimal(animal)
    assert.NilError(s.T(), err)
}

func (s *AdoptionServiceSuite) TestValidateAnimalEmptyName() {
    animal := &models.Animal{Name: "", Species: "Кот", AgeMonths: 12, Description: "Дружелюбный кот"}
    err := s.adoptionService.validateAnimal(animal)
    assert.Check(s.T(), err != nil)
}

func (s *AdoptionServiceSuite) TestValidateAnimalSpacesName() {
    animal := &models.Animal{Name: "  ", Species: "Кот", AgeMonths: 12, Description: "Дружелюбный кот"}
    err := s.adoptionService.validateAnimal(animal)
    assert.Check(s.T(), err != nil)
}

func (s *AdoptionServiceSuite) TestValidateAnimalLongName() {
    animal := &models.Animal{Name: strings.Repeat("А", 101), Species: "Кот", AgeMonths: 12, Description: "Дружелюбный кот"}
    err := s.adoptionService.validateAnimal(animal)
    assert.Check(s.T(), err != nil)
}

func (s *AdoptionServiceSuite) TestValidateAnimalEmptySpecies() {
    animal := &models.Animal{Name: "Барсик", Species: "", AgeMonths: 12, Description: "Дружелюбный кот"}
    err := s.adoptionService.validateAnimal(animal)
    assert.Check(s.T(), err != nil)
}

func (s *AdoptionServiceSuite) TestValidateAnimalLongSpecies() {
    animal := &models.Animal{Name: "Барсик", Species: strings.Repeat("A", 51), AgeMonths: 12, Description: "Дружелюбный кот"}
    err := s.adoptionService.validateAnimal(animal)
    assert.Check(s.T(), err != nil)
}

func (s *AdoptionServiceSuite) TestValidateAnimalLongBreed() {
    breed := strings.Repeat("A", 101)
    animal := &models.Animal{Name: "Барсик", Species: "Кот", Breed: &breed, AgeMonths: 12, Description: "Дружелюбный кот"}
    err := s.adoptionService.validateAnimal(animal)
    assert.Check(s.T(), err != nil)
}

func (s *AdoptionServiceSuite) TestValidateAnimalNegativeAge() {
    animal := &models.Animal{Name: "Барсик", Species: "Кот", AgeMonths: -1, Description: "Дружелюбный кот"}
    err := s.adoptionService.validateAnimal(animal)
    assert.Check(s.T(), err != nil)
}