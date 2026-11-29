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
    adoptionService := bootstrap.InitAdoptionService(adoptionStorage)
    adoptionAPI := bootstrap.InitAdoptionServiceAPI(adoptionService, cfg)
    bootstrap.AppRun(*adoptionAPI)
}