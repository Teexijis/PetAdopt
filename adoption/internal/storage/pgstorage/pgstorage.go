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
            %s VARCHAR(100) NOT NULL,
            %s VARCHAR(50) NOT NULL,
            %s VARCHAR(100),
            %s INTEGER NOT NULL CHECK (%s >= 0),
            %s TEXT NOT NULL,
            %s VARCHAR(20) NOT NULL DEFAULT 'available',
            CONSTRAINT animals_status_check
                CHECK (%s IN ('available', 'adopted'))
        )`, animalsTableName, AnimalIDColumnName, AnimalNameColumnName, AnimalSpeciesColumnName, AnimalBreedColumnName, 
		AnimalAgeMonthsColumnName, AnimalAgeMonthsColumnName, AnimalDescriptionColumnName, AnimalStatusColumnName, AnimalStatusColumnName)
    _, err := s.db.Exec(context.Background(), sql)
    if err != nil {
        return errors.Wrap(err, "ошибка создания таблицы animals")
    }

    sql = fmt.Sprintf(`
        CREATE TABLE IF NOT EXISTS %s (
            %s BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
            %s BIGINT NOT NULL REFERENCES %s(%s),
            %s BIGINT NOT NULL,
            %s VARCHAR(20) NOT NULL,
            %s TEXT NOT NULL,
            %s TEXT NOT NULL,
            %s VARCHAR(20) NOT NULL DEFAULT 'pending',
            %s TIMESTAMPTZ NOT NULL DEFAULT NOW(),
            CONSTRAINT adoption_requests_status_check
                CHECK (%s IN ('pending', 'approved', 'rejected'))
        )`, requestsTableName, RequestIDColumnName, RequestAnimalIDColumnName, animalsTableName, AnimalIDColumnName, 
		RequestUserIDColumnName, RequestContactPhoneColumnName, RequestHousingColumnName, RequestPetExperienceColumnName, 
		RequestStatusColumnName, RequestCreatedAtColumnName, RequestStatusColumnName)
    _, err = s.db.Exec(context.Background(), sql)
    if err != nil {
        return errors.Wrap(err, "ошибка создания таблицы adoption_requests")
    }

    sql = fmt.Sprintf(`
        CREATE UNIQUE INDEX IF NOT EXISTS unique_pending_request
        ON %s (%s, %s)
        WHERE %s = 'pending'
    `, requestsTableName, RequestUserIDColumnName, RequestAnimalIDColumnName, RequestStatusColumnName)

    _, err = s.db.Exec(context.Background(), sql)
    if err != nil {
        return errors.Wrap(err, "ошибка создания уникального индекса заявок")
    }

    return nil
}

func (s *PGstorage) Close() {
    s.db.Close()
}