package models

import "time"

type Notification struct {
    ID int64
    EventID string
    ApplicationID *int64
    Title string
    Message string
    CreatedAt time.Time
}

type UserNotification struct {
    ID int64
    ApplicationID *int64
    Title string
    Message string
    CreatedAt time.Time
    IsRead bool
}