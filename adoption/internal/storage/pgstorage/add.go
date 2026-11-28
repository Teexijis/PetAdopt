package pgstorage

import (
    "context"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "github.com/Masterminds/squirrel"
    "github.com/pkg/errors"
)

func (storage *PGstorage) AddAnimal(ctx context.Context, animal *models.Animal) (int64, error) {
    query := storage.addAnimalQuery(animal)
    queryText, args, err := query.ToSql()
    if err != nil {
        return 0, errors.Wrap(err, "ошибка формирования запроса")
    }

    var animalID int64
    err = storage.db.QueryRow(ctx, queryText, args...).Scan(&animalID)
    if err != nil {
        return 0, errors.Wrap(err, "ошибка добавления животного")
    }
    return animalID, nil
}

func (storage *PGstorage) addAnimalQuery(animal *models.Animal) squirrel.Sqlizer {
    return squirrel.Insert(animalsTableName).Columns(AnimalNameColumnName, AnimalSpeciesColumnName, AnimalBreedColumnName,
		AnimalAgeMonthsColumnName, AnimalDescriptionColumnName).Values(animal.Name, animal.Species, animal.Breed, animal.AgeMonths,
			animal.Description).Suffix("RETURNING id").PlaceholderFormat(squirrel.Dollar)
}


func (storage *PGstorage) AddAdoptionRequest(ctx context.Context, request *models.AdoptionRequest) (int64, error) {
    query := storage.addAdoptionRequestQuery(request)
    queryText, args, err := query.ToSql()
    if err != nil {
        return 0, errors.Wrap(err, "ошибка формирования запроса")
    }

    var requestID int64
    err = storage.db.QueryRow(ctx, queryText, args...).Scan(&requestID)
    if err != nil {
        return 0, errors.Wrap(err, "ошибка создания заявки")
    }
    return requestID, nil
}

func (storage *PGstorage) addAdoptionRequestQuery(request *models.AdoptionRequest) squirrel.Sqlizer {
    return squirrel.Insert(requestsTableName).Columns(RequestAnimalIDColumnName, RequestUserIDColumnName, RequestContactPhoneColumnName,
		RequestHousingColumnName, RequestPetExperienceColumnName).Values(request.AnimalID, request.UserID, request.ContactPhone, 
			request.Housing, request.PetExperience).Suffix("RETURNING id").PlaceholderFormat(squirrel.Dollar)
}
