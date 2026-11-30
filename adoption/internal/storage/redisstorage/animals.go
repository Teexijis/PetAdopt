package redisstorage

import (
	"context"
	"fmt"
	"encoding/json"
	"github.com/Teexijis/PetAdopt/adoption/internal/models"
	"github.com/redis/go-redis/v9"
)

func (storage *RedisStorage) GetAnimal(ctx context.Context, id int64) (*models.Animal, error) {
	key := fmt.Sprintf("animal:%d", id)
	data, err := storage.rclient.Get(ctx, key).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var animal models.Animal
	err = json.Unmarshal(data, &animal)
	if err != nil {
		return nil, err
	}

	return &animal, nil
}

func (storage *RedisStorage) SetAnimal(ctx context.Context, animal *models.Animal) error {
	key := fmt.Sprintf("animal:%d", animal.ID)
	data, err := json.Marshal(animal)
	if err != nil {
		return err
	}

	return storage.rclient.Set(ctx, key, data, storage.ttl).Err()
}

func (storage *RedisStorage) DeleteAnimal(ctx context.Context, id int64) error {
	key := fmt.Sprintf("animal:%d", id)
	return storage.rclient.Del(ctx, key).Err()
}