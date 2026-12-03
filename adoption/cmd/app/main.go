package main

import (
    "fmt"
    "os"
    "github.com/Teexijis/PetAdopt/adoption/config"
    "github.com/Teexijis/PetAdopt/adoption/internal/bootstrap"
)

func main() {
    cfg, err := config.LoadConfig(os.Getenv("configPath"))
    if err != nil {
        panic(fmt.Sprintf("ошибка парсинга конфига: %v", err))
    }
    adoptionStorage := bootstrap.InitPGStorage(cfg)
    defer adoptionStorage.Close()
	redisStorage := bootstrap.InitRedisStorage(cfg)
    defer redisStorage.Close()
	kafkaProducer := bootstrap.InitKafkaProducer(cfg)
	defer kafkaProducer.Close()
	accountClient := bootstrap.InitAccountClient(os.Getenv("AccountServiceAddr"))
    adoptionService := bootstrap.InitAdoptionService(adoptionStorage, accountClient, redisStorage, kafkaProducer, cfg)
    adoptionAPI := bootstrap.InitAdoptionServiceAPI(adoptionService, cfg)
    bootstrap.AppRun(*adoptionAPI)
}