package pgstorage

import (
    "context"
    "fmt"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/pkg/errors"
)

type PGstorage struct {
    db *pgxpool.Pool
}

func NewPGStorage(connString string) (*PGstorage, error) {
    config, err := pgxpool.ParseConfig(connString)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка парсинга конфига")
    }

    db, err := pgxpool.NewWithConfig(context.Background(), config)
    if err != nil {
        return nil, errors.Wrap(err, "ошибка подключения")
    }

    storage := &PGstorage{
        db: db,
    }

    err = storage.initTables()
    if err != nil {
        db.Close()
        return nil, err
    }

    return storage, nil
}

func (s *PGstorage) initTables() error {
    sql := fmt.Sprintf(`
        CREATE TABLE IF NOT EXISTS %s (
            %s BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
            %s UUID NOT NULL UNIQUE,
            %s BIGINT,
            %s VARCHAR(100) NOT NULL,
            %s TEXT NOT NULL,
            %s TIMESTAMPTZ NOT NULL DEFAULT NOW()
        )`, notificationsTableName, NotificationIDColumnName, NotificationEventIDColumnName, NotificationApplicationIDColumnName,
		NotificationTitleColumnName, NotificationMessageColumnName, NotificationCreatedAtColumnName)
    _, err := s.db.Exec(context.Background(), sql)
    if err != nil {
        return errors.Wrap(err, "ошибка создания таблицы notifications")
    }

    sql = fmt.Sprintf(`
        CREATE TABLE IF NOT EXISTS %s (
            %s BIGINT NOT NULL REFERENCES %s(%s),
            %s BIGINT NOT NULL,
            %s BOOLEAN NOT NULL DEFAULT FALSE,
            PRIMARY KEY (%s, %s)
        )`, recipientsTableName, RecipientNotificationIDColumnName, notificationsTableName, NotificationIDColumnName,
		RecipientUserIDColumnName, RecipientIsReadColumnName, RecipientNotificationIDColumnName, RecipientUserIDColumnName)

    _, err = s.db.Exec(context.Background(), sql)
    if err != nil {
        return errors.Wrap(err, "ошибка создания таблицы notification_recipients")
    }
    return nil
}

func (s *PGstorage) Close() {
    s.db.Close()
}