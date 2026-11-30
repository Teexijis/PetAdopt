package bootstrap

import (
    "fmt"
    "github.com/Teexijis/PetAdopt/adoption/config"
    "github.com/Teexijis/PetAdopt/adoption/internal/storage/redisstorage"
)

func InitRedisStorage(cfg *config.Config) *redisstorage.RedisStorage {
    addr := fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port)
    return redisstorage.NewRedisStorage(addr, cfg.Redis.TTL)
}