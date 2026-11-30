package bootstrap

import (
    "github.com/Teexijis/PetAdopt/adoption/internal/services/adoptionService"
    "github.com/Teexijis/PetAdopt/adoption/internal/storage/pgstorage"
)

func InitAdoptionService(storage *pgstorage.PGstorage, accountClient adoptionService.AccountClient,
	animalCache adoptionService.AnimalCache) *adoptionService.AdoptionService {
    return adoptionService.NewAdoptionService(storage, accountClient, animalCache)
}