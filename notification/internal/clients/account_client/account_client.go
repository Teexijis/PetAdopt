package account_client

import (
    "context"
    "github.com/Teexijis/PetAdopt/notification/internal/pb/account_api"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    "github.com/pkg/errors"
)

type AccountClient struct {
    conn *grpc.ClientConn
    client account_api.AccountServiceClient
}

func NewAccountClient(address string) (*AccountClient, error) {
    conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        return nil, errors.Wrap(err, "ошибка создания клиента account-service")
    }
    return &AccountClient{conn: conn, client: account_api.NewAccountServiceClient(conn)}, nil
}


func (c *AccountClient) GetAdminIDs(ctx context.Context) ([]int64, error) {
    response, err := c.client.GetAdminIds(ctx, &account_api.GetAdminIdsRequest{})
    if err != nil {
        return nil, errors.Wrap(err, "ошибка получения администраторов")
    }

    return response.GetAdminIds(), nil
}