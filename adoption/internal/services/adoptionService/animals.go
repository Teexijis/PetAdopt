package adoptionService

import (
    "context"
	"log"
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
    animal, err := service.animalCache.GetAnimal(ctx, id)
    if err == nil && animal != nil {
        return animal, nil
    }
	if err != nil {
        log.Printf("ошибка получения животного %d из redis: %v", id, err)
    }

    animal, err = service.adoptionStorage.GetAnimalByID(ctx, id)
    if err != nil {
        return nil, err
    }

    if animal != nil {
        err = service.animalCache.SetAnimal(ctx, animal)
		if err != nil {
            log.Printf("ошибка сохранения животного %d в redis: %v", id, err)
        }
    }
    return animal, nil
}

func (service *AdoptionService) UpdateAnimal(ctx context.Context, animal *models.Animal) error {
    err := service.validateAnimal(animal)
    if err != nil {
        return err
    }
    err = service.adoptionStorage.UpdateAnimal(ctx, animal)
    if err != nil {
        return err
    }

    err = service.animalCache.DeleteAnimal(ctx, animal.ID)
    if err != nil {
        log.Printf("ошибка удаления животного %d из redis: %v", animal.ID, err)
    }
    return nil
}