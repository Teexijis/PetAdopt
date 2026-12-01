package pgstorage

import (
    "context"
    "github.com/Teexijis/PetAdopt/notification/internal/models"
    "github.com/Masterminds/squirrel"
    "github.com/pkg/errors"
)

func (storage *PGstorage) AddNotification(ctx context.Context, notification *models.Notification, userIDs []int64) error {
    tx, err := storage.db.Begin(ctx)
    if err != nil {
        return errors.Wrap(err, "ошибка начала транзакции")
    }
    defer tx.Rollback(ctx)

    notificationQuery := storage.addNotificationQuery(notification)
    query, args, err := notificationQuery.ToSql()
    if err != nil {
        return errors.Wrap(err, "ошибка формирования запроса")
    }

    var notificationID int64
    err = tx.QueryRow(ctx, query, args...).Scan(&notificationID)
    if err != nil {
        return errors.Wrap(err, "ошибка создания уведомления")
    }

    recipientQuery := storage.addRecipientsQuery(notificationID, userIDs)
    query, args, err = recipientQuery.ToSql()
    if err != nil {
        return errors.Wrap(err, "ошибка формирования запроса")
    }

    _, err = tx.Exec(ctx, query, args...)
    if err != nil {
        return errors.Wrap(err, "ошибка добавления получателей")
    }

    err = tx.Commit(ctx)
    if err != nil {
        return errors.Wrap(err, "ошибка транзакции")
    }
    return nil
}

func (storage *PGstorage) addNotificationQuery(notification *models.Notification) squirrel.Sqlizer {
    q := squirrel.Insert(notificationsTableName).Columns(NotificationEventIDColumnName, NotificationApplicationIDColumnName, 
		NotificationTitleColumnName, NotificationMessageColumnName).Values(notification.EventID, notification.ApplicationID,
			notification.Title, notification.Message).Suffix("RETURNING " + NotificationIDColumnName).PlaceholderFormat(squirrel.Dollar)

    return q
}

func (storage *PGstorage) addRecipientsQuery(notificationID int64, userIDs []int64) squirrel.Sqlizer {
    q := squirrel.Insert(recipientsTableName).Columns(RecipientNotificationIDColumnName, RecipientUserIDColumnName).PlaceholderFormat(squirrel.Dollar)

    for i := 0; i < len(userIDs); i++ {
        q = q.Values(notificationID, userIDs[i])
    }

    return q
}