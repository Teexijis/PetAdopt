package pgstorage

import (
    "context"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "github.com/Masterminds/squirrel"
    "github.com/pkg/errors"
)

func (storage *PGstorage) GetAnimals(ctx context.Context) ([]*models.Animal, error) {
    query := storage.getAnimalsQuery()
    queryText, args, err := query.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "ошибка формирования запроса")
    }

    rows, err := storage.db.Query(ctx, queryText, args...)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка получения животных")
    }

    var animals []*models.Animal
    for rows.Next() {
        var animal models.Animal
        err = rows.Scan(&animal.ID, &animal.Name, &animal.Species, &animal.Breed, &animal.AgeMonths, &animal.Description, &animal.Status)
        if err != nil {
            return nil, errors.Wrap(err, "ошибка чтения животного")
        }
        animals = append(animals, &animal)
    }
    return animals, nil
}

func (storage *PGstorage) getAnimalsQuery() squirrel.Sqlizer {
    q := squirrel.Select(AnimalIDColumnName, AnimalNameColumnName, AnimalSpeciesColumnName, AnimalBreedColumnName,
		AnimalAgeMonthsColumnName, AnimalDescriptionColumnName, AnimalStatusColumnName).From(animalsTableName).PlaceholderFormat(squirrel.Dollar)
	
	return q
}

func (storage *PGstorage) GetAnimalByID(ctx context.Context, id int64) (*models.Animal, error) {
    query := storage.getAnimalByIDQuery(id)
    queryText, args, err := query.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "ошибка формирования запроса")
    }

    var animal models.Animal
    err = storage.db.QueryRow(ctx, queryText, args...).Scan(&animal.ID, &animal.Name, &animal.Species, &animal.Breed, &animal.AgeMonths, 
		&animal.Description, &animal.Status)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка получения животного")
    }

    return &animal, nil
}

func (storage *PGstorage) getAnimalByIDQuery(id int64) squirrel.Sqlizer {
    q := squirrel.Select(AnimalIDColumnName, AnimalNameColumnName, AnimalSpeciesColumnName, AnimalBreedColumnName, 
		AnimalAgeMonthsColumnName, AnimalDescriptionColumnName, AnimalStatusColumnName).From(animalsTableName).
		Where(squirrel.Eq{AnimalIDColumnName: id}).PlaceholderFormat(squirrel.Dollar)

	return q
}

func (storage *PGstorage) GetAdoptionRequestByID(ctx context.Context, id int64) (*models.AdoptionRequest, error) {
    query := storage.getAdoptionRequestByIDQuery(id)
    queryText, args, err := query.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "ошибка формирования запроса")
    }

    var req models.AdoptionRequest
    err = storage.db.QueryRow(ctx, queryText, args...).Scan(&req.ID, &req.AnimalID, &req.UserID, &req.ContactPhone, 
		&req.Housing, &req.PetExperience, &req.Status, &req.CreatedAt)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка получения заявки")
    }

    return &req, nil
}

func (storage *PGstorage) getAdoptionRequestByIDQuery(id int64) squirrel.Sqlizer {
    q := squirrel.Select(RequestIDColumnName, RequestAnimalIDColumnName, RequestUserIDColumnName, RequestContactPhoneColumnName, 
		RequestHousingColumnName, RequestPetExperienceColumnName, RequestStatusColumnName, RequestCreatedAtColumnName).From(requestsTableName).
        Where(squirrel.Eq{RequestIDColumnName: id}).PlaceholderFormat(squirrel.Dollar)

	return q
}
// для grpc
func (storage *PGstorage) GetUserApplicationStats(ctx context.Context, userID int64) (*models.ApplicationStats, error) {
    query := storage.getUserApplicationStatsQuery(userID)
    queryText, args, err := query.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "ошибка формирования запроса")
    }

    var st models.ApplicationStats
    err = storage.db.QueryRow(ctx, queryText, args...).Scan(&st.Total, &st.Pending, &st.Approved, &st.Rejected)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка получения статистики заявок")
    }
    return &st, nil
}

func (storage *PGstorage) getUserApplicationStatsQuery(userID int64) squirrel.Sqlizer {
    q := squirrel.Select("COUNT(*)",
        "COUNT(*) FILTER (WHERE status = 'pending')",
        "COUNT(*) FILTER (WHERE status = 'approved')",
        "COUNT(*) FILTER (WHERE status = 'rejected')").From(requestsTableName).Where(squirrel.Eq{RequestUserIDColumnName: userID}).
        PlaceholderFormat(squirrel.Dollar)

    return q
}

func (storage *PGstorage) GetRequestsByUserID(ctx context.Context, userID int64) ([]*models.AdoptionRequest, error) {
    query := storage.getRequestsByUserIDQuery(userID)
    queryText, args, err := query.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "ошибка формирования запроса")
    }

    rows, err := storage.db.Query(ctx, queryText, args...)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка получения заявок пользователя")
    }
    var requests []*models.AdoptionRequest
    for rows.Next() {
        var req models.AdoptionRequest
        err = rows.Scan(&req.ID, &req.AnimalID, &req.UserID, &req.ContactPhone, &req.Housing, &req.PetExperience, 
			&req.Status, &req.CreatedAt)
        if err != nil {
            return nil, errors.Wrap(err, "ошибка чтения заявки")
        }
        requests = append(requests, &req)
    }
    return requests, nil
}

func (storage *PGstorage) getRequestsByUserIDQuery(userID int64) squirrel.Sqlizer {
    q := squirrel.Select(RequestIDColumnName, RequestAnimalIDColumnName, RequestUserIDColumnName,
        RequestContactPhoneColumnName, RequestHousingColumnName, RequestPetExperienceColumnName,
        RequestStatusColumnName, RequestCreatedAtColumnName).From(requestsTableName).
        Where(squirrel.Eq{RequestUserIDColumnName: userID}).PlaceholderFormat(squirrel.Dollar)

    return q
}

func (storage *PGstorage) GetAllRequests(ctx context.Context) ([]*models.AdoptionRequest, error) {
    query := storage.getAllRequestsQuery()
    queryText, args, err := query.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "ошибка формирования запроса")
    }

    rows, err := storage.db.Query(ctx, queryText, args...)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка получения всех заявок")
    }
    var requests []*models.AdoptionRequest
    for rows.Next() {
        var req models.AdoptionRequest
        err = rows.Scan(&req.ID, &req.AnimalID, &req.UserID, &req.ContactPhone, &req.Housing, &req.PetExperience,
			 &req.Status, &req.CreatedAt)
        if err != nil {
            return nil, errors.Wrap(err, "ошибка чтения заявки")
        }
        requests = append(requests, &req)
    }
    return requests, nil
}

func (storage *PGstorage) getAllRequestsQuery() squirrel.Sqlizer {
    q := squirrel.Select(RequestIDColumnName, RequestAnimalIDColumnName, RequestUserIDColumnName, RequestContactPhoneColumnName, 
		RequestHousingColumnName, RequestPetExperienceColumnName, RequestStatusColumnName, RequestCreatedAtColumnName).From(requestsTableName).PlaceholderFormat(squirrel.Dollar)

    return q
}