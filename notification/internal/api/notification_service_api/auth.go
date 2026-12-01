package notification_service_api

import (
    "context"
    "strconv"
    "strings"

    "github.com/golang-jwt/jwt/v5"
    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/metadata"
    "google.golang.org/grpc/status"
)

type TokenClaims struct {
    Role string `json:"role"`
    jwt.RegisteredClaims
}

// Получение пользователя из JWT
func (a *NotificationServiceAPI) GetUserFromToken(ctx context.Context) (int64, string, error) {
    md, _ := metadata.FromIncomingContext(ctx)
    authorization := md.Get("authorization")

    if len(authorization) != 1 {
        return 0, "", status.Error(codes.Unauthenticated, "необходима авторизация")
    }

    parts := strings.Fields(authorization[0])
    if len(parts) != 2 || parts[0] != "Bearer" {
        return 0, "", status.Error(codes.Unauthenticated, "неверный формат токена")
    }

    claims := &TokenClaims{}

    token, err := jwt.ParseWithClaims(
        parts[1],
        claims,
        func(token *jwt.Token) (interface{}, error) {
            return a.jwtSecret, nil
        },
        jwt.WithValidMethods([]string{"HS256"}),
        jwt.WithExpirationRequired(),
    )

    if err != nil || !token.Valid {
        return 0, "", status.Error(codes.Unauthenticated, "недействительный токен")
    }

    userID, err := strconv.ParseInt(claims.Subject, 10, 64)
    if err != nil || userID <= 0 {
        return 0, "", status.Error(codes.Unauthenticated, "неверный ID пользователя")
    }

    if claims.Role != "user" && claims.Role != "admin" {
        return 0, "", status.Error(codes.Unauthenticated, "неверная роль пользователя")
    }

    return userID, claims.Role, nil
}