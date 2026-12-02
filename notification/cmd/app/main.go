package main

import (
    "fmt"
    "os"
    "github.com/Teexijis/PetAdopt/notification/config"
    "github.com/Teexijis/PetAdopt/notification/internal/bootstrap"
)

func main() {
    cfg, err := config.LoadConfig(os.Getenv("configPath"))
    if err != nil {
        panic(fmt.Sprintf("ошибка парсинга конфига: %v", err))
    }

    notificationStorage := bootstrap.InitPGStorage(cfg)
    defer notificationStorage.Close()
	accountClient := bootstrap.InitAccountClient("localhost:50051")
	notificationService := bootstrap.InitNotificationService(notificationStorage, accountClient)
	notificationProcessor := bootstrap.InitNotificationProcessor(notificationService)
    notificationConsumer := bootstrap.InitNotificationConsumer(cfg, notificationProcessor)
	notificationAPI := bootstrap.InitNotificationServiceAPI(notificationService, cfg)
	bootstrap.AppRun(*notificationAPI, notificationConsumer)
}