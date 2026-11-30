package account_client

import (
    "context"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
    "github.com/Teexijis/PetAdopt/adoption/internal/pb/account_api"
    "github.com/pkg/errors"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

type AccountClient struct {
    conn *grpc.ClientConn
    client account_api.AccountServiceClient
}

func NewAccountClient(addr string) (*AccountClient, error) {
    conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        return nil, errors.Wrap(err, "ошибка создания клиента account-service")
    }
    return &AccountClient{conn: conn, client: account_api.NewAccountServiceClient(conn)}, nil
}



func (c *AccountClient) GetUserProfile(ctx context.Context, userID int64) (*models.UserProfile, error) {
    resp, err := c.client.GetUserProfile(ctx, &account_api.GetUserProfileRequest{UserId: userID})
    if err != nil {
        return nil, errors.Wrap(err, "ошибка получения данных пользователя")
    }
	
    return &models.UserProfile{
        FullName: resp.FullName,
        Email: resp.Email,
        Phone: resp.Phone}, nil
}