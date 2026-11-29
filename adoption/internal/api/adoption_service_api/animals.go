package adoption_service_api

import (
    "context"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "github.com/Teexijis/PetAdopt/adoption/internal/pb/adoption_api"
    proto_models "github.com/Teexijis/PetAdopt/adoption/internal/pb/models"
    "github.com/samber/lo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *AdoptionServiceAPI) AddAnimal(ctx context.Context, req *adoption_api.AddAnimalRequest) (*adoption_api.AddAnimalResponse, error) {
	_, role, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }
    if role != "admin" {
        return nil, status.Error(codes.PermissionDenied, "недостаточно прав")
    }
    animalID, err := s.adoptionService.AddAnimal(ctx, mapAnimalUpsert(req.GetAnimal()))
    if err != nil {
        return nil, err
    }
    return &adoption_api.AddAnimalResponse{Id: animalID}, nil
}

func (s *AdoptionServiceAPI) GetAnimals(ctx context.Context, req *adoption_api.GetAnimalsRequest) (*adoption_api.GetAnimalsResponse, error) {
	_, _, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    animals, err := s.adoptionService.GetAnimals(ctx)
    if err != nil {
        return nil, err
    }
    return &adoption_api.GetAnimalsResponse{Animals: mapAnimalsResponse(animals)}, nil
}

func (s *AdoptionServiceAPI) GetAnimalByID(ctx context.Context, req *adoption_api.GetAnimalByIDRequest) (*adoption_api.GetAnimalByIDResponse, error) {
	_, _, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }

    animal, err := s.adoptionService.GetAnimalByID(ctx, req.GetId())
    if err != nil {
        return nil, err
    }
    return &adoption_api.GetAnimalByIDResponse{Animal: mapAnimalResponse(animal)}, nil
}

func (s *AdoptionServiceAPI) UpdateAnimal(ctx context.Context, req *adoption_api.UpdateAnimalRequest) (*adoption_api.UpdateAnimalResponse, error) {
	_, role, err := s.GetUserFromToken(ctx)
    if err != nil {
        return nil, err
    }
	if role != "admin" {
        return nil, status.Error(codes.PermissionDenied, "недостаточно прав")
    }

    animal := mapAnimalUpsert(req.GetAnimal())
    animal.ID = req.GetId()
    err = s.adoptionService.UpdateAnimal(ctx, animal)
    if err != nil {
        return nil, err
    }

    return &adoption_api.UpdateAnimalResponse{}, nil
}

func mapAnimalUpsert(animal *proto_models.AnimalUpsertModel) *models.Animal {
    return &models.Animal{
        Name: animal.Name,
        Species: animal.Species,
        Breed: animal.Breed,
        AgeMonths: animal.AgeMonths,
        Description: animal.Description}
}

func mapAnimalResponse(animal *models.Animal) *proto_models.AnimalModel {
    return &proto_models.AnimalModel{
        Id: animal.ID,
        Name: animal.Name,
        Species: animal.Species,
        Breed: animal.Breed,
        AgeMonths: animal.AgeMonths,
        Description: animal.Description,
        Status: animal.Status}
}

func mapAnimalsResponse(animals []*models.Animal) []*proto_models.AnimalModel {
    return lo.Map(animals, func(animal *models.Animal, _ int) *proto_models.AnimalModel {
        return mapAnimalResponse(animal)})
}