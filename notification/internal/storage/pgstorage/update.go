package pgstorage

import (
    "context"

    "github.com/Masterminds/squirrel"
    "github.com/pkg/errors"
)

func (storage *PGstorage) MarkRead(ctx context.Context, notificationID int64, userID int64) error {
    q := storage.markReadQuery(notificationID, userID)
    query, args, err := q.ToSql()
    if err != nil {
        return errors.Wrap(err, "ошибка формирования запроса")
    }

    result, err := storage.db.Exec(ctx, query, args...)
    if err != nil {
        return errors.Wrap(err, "ошибка изменения статуса уведомления")
    }
    if result.RowsAffected() == 0 {
        return errors.New("уведомление не найдено")
    }

    return nil
}

func (storage *PGstorage) markReadQuery(notificationID int64, userID int64) squirrel.Sqlizer {
    q := squirrel.Update(recipientsTableName).Set(RecipientIsReadColumnName, true).
        Where(squirrel.Eq{RecipientNotificationIDColumnName: notificationID, RecipientUserIDColumnName: userID}).
		PlaceholderFormat(squirrel.Dollar)

    return q
}