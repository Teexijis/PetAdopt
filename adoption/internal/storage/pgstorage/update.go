package pgstorage

import (
    "context"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "github.com/Masterminds/squirrel"
    "github.com/pkg/errors"
)


func (storage *PGstorage) UpdateAnimal(ctx context.Context, animal *models.Animal) error {
    query := storage.updateAnimalQuery(animal)
    queryText, args, err := query.ToSql()
    if err != nil {
        return errors.Wrap(err, "ошибка формирования запроса")
    }

    result, err := storage.db.Exec(ctx, queryText, args...)
    if err != nil {
        return errors.Wrap(err, "ошибка обновления животного")
    }

    if result.RowsAffected() == 0 {
        return errors.New("животное не найдено")
    }

    return nil
}

func (storage *PGstorage) updateAnimalQuery(an *models.Animal) squirrel.Sqlizer {
    q := squirrel.Update(animalsTableName).Set(AnimalNameColumnName, an.Name).Set(AnimalSpeciesColumnName, an.Species).
        Set(AnimalBreedColumnName, an.Breed).Set(AnimalAgeMonthsColumnName, an.AgeMonths).
		Set(AnimalDescriptionColumnName, an.Description).Where(squirrel.Eq{AnimalIDColumnName: an.ID}).PlaceholderFormat(squirrel.Dollar)

    return q
}


func (storage *PGstorage) UpdateRequestStatus(ctx context.Context, requestID int64, status string) error {
    query := storage.updateRequestStatusQuery(requestID, status)
    queryText, args, err := query.ToSql()
    if err != nil {
        return errors.Wrap(err, "ошибка формирования запроса")
    }

    result, err := storage.db.Exec(ctx, queryText, args...)
    if err != nil {
        return errors.Wrap(err, "ошибка изменения статуса заявки")
    }

    if result.RowsAffected() == 0 {
        return errors.New("заявка не найдена")
    }

    return nil
}

func (storage *PGstorage) updateRequestStatusQuery(requestID int64, status string) squirrel.Sqlizer {
    q := squirrel.Update(requestsTableName).Set(RequestStatusColumnName, status).
        Where(squirrel.Eq{RequestIDColumnName: requestID}).PlaceholderFormat(squirrel.Dollar)
    return q
}

func (storage *PGstorage) ApproveRequest(ctx context.Context, requestID int64) (*models.ApproveRequestResult, error) {
    tx, err := storage.db.Begin(ctx)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка начала транзакции")
    }
    defer tx.Rollback(ctx)

    // айдишник животного из заявки
    animalIDQuery := squirrel.Select(RequestAnimalIDColumnName).From(requestsTableName).
        Where(squirrel.Eq{RequestIDColumnName: requestID}).PlaceholderFormat(squirrel.Dollar)

    query, args, err := animalIDQuery.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "ошибка формирования запроса")
    }

    var animalID int64
    err = tx.QueryRow(ctx, query, args...).Scan(&animalID)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка получения животного заявки")
    }

    // статус животного меняется на adopted
    animalQuery := squirrel.Update(animalsTableName).Set(AnimalStatusColumnName, models.AnimalStatusAdopted).
	Where(squirrel.Eq{AnimalIDColumnName: animalID,
		 AnimalStatusColumnName: models.AnimalStatusAvailable}).Suffix("RETURNING " + AnimalNameColumnName).PlaceholderFormat(squirrel.Dollar)

    query, args, err = animalQuery.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "ошибка формирования запроса")
    }

    var animalName string
	err = tx.QueryRow(ctx, query, args...).Scan(&animalName)

	if err != nil {
		return nil, errors.Wrap(err, "ошибка изменения статуса животного")
	}

    approveQuery := squirrel.Update(requestsTableName).Set(RequestStatusColumnName, models.RequestStatusApproved).
        Where(squirrel.Eq{RequestIDColumnName: requestID, RequestStatusColumnName: models.RequestStatusPending}).
		Suffix("RETURNING " + RequestUserIDColumnName).PlaceholderFormat(squirrel.Dollar)

    query, args, err = approveQuery.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "ошибка формирования запроса")
    }

	var approvedUserID int64
    err = tx.QueryRow(ctx, query, args...).Scan(&approvedUserID)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка одобрения заявки")
	}

    // отклонение остальных заявок на пристроенное животное
    rejectQuery := squirrel.Update(requestsTableName).Set(RequestStatusColumnName, models.RequestStatusRejected).
        Where(squirrel.Eq{RequestAnimalIDColumnName: animalID, RequestStatusColumnName: models.RequestStatusPending}).
        Where(squirrel.NotEq{RequestIDColumnName: requestID}).Suffix("RETURNING " + RequestUserIDColumnName).PlaceholderFormat(squirrel.Dollar)

    query, args, err = rejectQuery.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "ошибка формирования запроса")
    }
    rows, err := tx.Query(ctx, query, args...)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка отклонения остальных заявок")
    }

	rejectedUserIDs := make([]int64, 0)
	for rows.Next() {
        var userID int64

        err = rows.Scan(&userID)
        if err != nil {
            return nil, errors.Wrap(err, "ошибка получения пользователя")
        }

        rejectedUserIDs = append(rejectedUserIDs, userID)
    }

    if err = rows.Err(); err != nil {
        return nil, errors.Wrap(err, "ошибка получения отклонённых заявок")
    }

    err = tx.Commit(ctx)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка подтверждения транзакции")
    }
    return &models.ApproveRequestResult{
        AnimalID: animalID,
        AnimalName: animalName,
        ApprovedUserID: approvedUserID,
        RejectedUserIDs: rejectedUserIDs}, nil
}