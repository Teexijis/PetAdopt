package adoptionService

import (
    "context"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
)

func (service *AdoptionService) GetUserApplicationStats(ctx context.Context, userID int64) (*models.ApplicationStats, error) {
    return service.adoptionStorage.GetUserApplicationStats(ctx, userID)
}