package bootstrap

import (
    "github.com/Teexijis/PetAdopt/adoption/config"
    "github.com/Teexijis/PetAdopt/adoption/internal/api/adoption_service_api"
    "github.com/Teexijis/PetAdopt/adoption/internal/services/adoptionService"
)

func InitAdoptionServiceAPI(adoptionService *adoptionService.AdoptionService, cfg *config.Config) *adoption_service_api.AdoptionServiceAPI {
    return adoption_service_api.NewAdoptionServiceAPI(adoptionService, []byte(cfg.JWT.Secret))
}