package redisstorage

import (
    "time"
    "github.com/redis/go-redis/v9"
)

type RedisStorage struct {
    rclient *redis.Client
    ttl time.Duration
}


func NewRedisStorage(addr string, ttl time.Duration) *RedisStorage {
    client := redis.NewClient(&redis.Options{Addr: addr})
    return &RedisStorage{rclient: client, ttl: ttl}
}

func (storage *RedisStorage) Close() error {
    return storage.rclient.Close()
}