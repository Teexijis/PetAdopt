package models

type NotificationRecipient struct {
    NotificationID int64
    UserID int64
    IsRead bool
}