package adoption_client

import (
    "context"
    "github.com/Teexijis/PetAdopt/account/internal/models"
    "github.com/Teexijis/PetAdopt/account/internal/pb/adoption_api"
    "github.com/pkg/errors"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

type AdoptionClient struct {
    conn *grpc.ClientConn
    client adoption_api.AdoptionServiceClient
}

func NewAdoptionClient(addr string) (*AdoptionClient, error) {
    conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        return nil, errors.Wrap(err, "ошибка создания клиента adoption-service")
    }
    return &AdoptionClient{conn: conn, client: adoption_api.NewAdoptionServiceClient(conn)}, nil
}



func (c *AdoptionClient) GetUserApplicationStats(ctx context.Context, userID int64) (*models.ApplicationStats, error) {
    resp, err := c.client.GetUserApplicationStats(ctx, &adoption_api.GetUserApplicationStatsRequest{UserId: userID})
    if err != nil {
        return nil, errors.Wrap(err, "ошибка получения статистики заявок пользователя")
    }

    return &models.ApplicationStats{
        Total: resp.Total,
        Pending: resp.Pending,
        Approved: resp.Approved,
        Rejected: resp.Rejected}, nil
}