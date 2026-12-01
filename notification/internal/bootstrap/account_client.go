package bootstrap

import (
    "fmt"
    "github.com/Teexijis/PetAdopt/notification/internal/clients/account_client"
)

func InitAccountClient(addr string) *account_client.AccountClient {
    client, err := account_client.NewAccountClient(addr)
    if err != nil {
        panic(fmt.Errorf("ошибка инициализации account-клиента: %w", err))
    }
    return client
}