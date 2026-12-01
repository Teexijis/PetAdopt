package pgstorage

import (
    "context"

    "github.com/Masterminds/squirrel"
    "github.com/pkg/errors"
)

func (storage *PGstorage) MarkAllRead(ctx context.Context, userID int64) error {
    q := storage.markAllReadQuery(userID)
    query, args, err := q.ToSql()
    if err != nil {
        return errors.Wrap(err, "ошибка формирования запроса")
    }
    _, err = storage.db.Exec(ctx, query, args...)
    if err != nil {
        return errors.Wrap(err, "ошибка изменения статуса уведомлений")
    }

    return nil
}

func (storage *PGstorage) markAllReadQuery(userID int64) squirrel.Sqlizer {
    q := squirrel.Update(recipientsTableName).Set(RecipientIsReadColumnName, true).
        Where(squirrel.Eq{RecipientUserIDColumnName: userID, RecipientIsReadColumnName: false}).PlaceholderFormat(squirrel.Dollar)

    return q
}