package adoptionService

import (
    "context"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
)

func (service *AdoptionService) AddAnimal(ctx context.Context, animal *models.Animal) (int64, error) {
    err := service.validateAnimal(animal)
	if err != nil {
    	return 0, err
	}
    return service.adoptionStorage.AddAnimal(ctx, animal)
}

func (service *AdoptionService) GetAnimals(ctx context.Context) ([]*models.Animal, error) {
    return service.adoptionStorage.GetAnimals(ctx)
}

func (service *AdoptionService) GetAnimalByID(ctx context.Context, id int64) (*models.Animal, error) {
    return service.adoptionStorage.GetAnimalByID(ctx, id)
}

func (service *AdoptionService) UpdateAnimal(ctx context.Context, animal *models.Animal) error {
    err := service.validateAnimal(animal)
	if err != nil {
    	return err
	}
    return service.adoptionStorage.UpdateAnimal(ctx, animal)
}