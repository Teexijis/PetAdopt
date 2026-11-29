package bootstrap

import (
    "fmt"
    "github.com/Teexijis/PetAdopt/account/internal/clients/adoption_client"
)

func InitAdoptionClient(addr string) *adoption_client.AdoptionClient {
    client, err := adoption_client.NewAdoptionClient(addr)
    if err != nil {
        panic(fmt.Errorf("ошибка инициализации adoption-клиента: %w", err))
    }
    return client
}