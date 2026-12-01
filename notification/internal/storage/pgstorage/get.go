package pgstorage

import (
    "context"
    "github.com/Teexijis/PetAdopt/notification/internal/models"
    "github.com/Masterminds/squirrel"
    "github.com/pkg/errors"
)


func (storage *PGstorage) GetNotificationsByUserID(ctx context.Context, userID int64) ([]*models.UserNotification, error) {
    q := storage.getNotificationsByUserIDQuery(userID)
    query, args, err := q.ToSql()
    if err != nil {
        return nil, errors.Wrap(err, "ошибка формирования запроса")
    }

    rows, err := storage.db.Query(ctx, query, args...)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка получения уведомлений")
    }

    notifications := make([]*models.UserNotification, 0)

    for rows.Next() {
        var notification models.UserNotification
        err = rows.Scan(&notification.ID, &notification.ApplicationID, &notification.Title, &notification.Message, &notification.CreatedAt, &notification.IsRead)
        if err != nil {
            return nil, errors.Wrap(err, "ошибка чтения уведомления")
        }
        notifications = append(notifications, &notification)
    }

    return notifications, nil
}


func (storage *PGstorage) getNotificationsByUserIDQuery(userID int64) squirrel.Sqlizer {
    q := squirrel.Select(NotificationIDColumnName, NotificationApplicationIDColumnName, NotificationTitleColumnName,
        NotificationMessageColumnName, NotificationCreatedAtColumnName, RecipientIsReadColumnName).From(notificationsTableName).
        Join(recipientsTableName + " ON " + NotificationIDColumnName + " = " + RecipientNotificationIDColumnName).
        Where(squirrel.Eq{RecipientUserIDColumnName: userID}).OrderBy(NotificationCreatedAtColumnName + " DESC").PlaceholderFormat(squirrel.Dollar)

    return q
}

func (storage *PGstorage) GetUnreadCount(ctx context.Context, userID int64) (int64, error) {
    q := storage.getUnreadCountQuery(userID)
    query, args, err := q.ToSql()
    if err != nil {
        return 0, errors.Wrap(err, "ошибка формирования запроса")
    }

    var count int64
    err = storage.db.QueryRow(ctx, query, args...).Scan(&count)
    if err != nil {
        return 0, errors.Wrap(err, "ошибка получения количества непрочитанных уведомлений")
    }

    return count, nil
}

func (storage *PGstorage) getUnreadCountQuery(userID int64) squirrel.Sqlizer {
    q := squirrel.Select("COUNT(*)").From(recipientsTableName).
	Where(squirrel.Eq{RecipientUserIDColumnName: userID, RecipientIsReadColumnName: false}).PlaceholderFormat(squirrel.Dollar)

    return q
}