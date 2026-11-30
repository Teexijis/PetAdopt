package bootstrap

import (
    "github.com/Teexijis/PetAdopt/adoption/internal/services/adoptionService"
    "github.com/Teexijis/PetAdopt/adoption/internal/storage/pgstorage"
	"github.com/Teexijis/PetAdopt/adoption/config"
)

func InitAdoptionService(storage *pgstorage.PGstorage, accountClient adoptionService.AccountClient,
	animalCache adoptionService.AnimalCache, eventProducer adoptionService.EventProducer, cfg *config.Config) *adoptionService.AdoptionService {
    return adoptionService.NewAdoptionService(storage, accountClient, animalCache, eventProducer, cfg.Kafka.AdoptionTopicName, cfg.Kafka.AnimalTopicName)
}