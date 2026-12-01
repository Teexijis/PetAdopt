package pgstorage

const (
    notificationsTableName = "notifications"
    recipientsTableName = "notification_recipients"
    NotificationIDColumnName = "id"
    NotificationEventIDColumnName = "event_id"
    NotificationApplicationIDColumnName = "application_id"
    NotificationTitleColumnName = "title"
    NotificationMessageColumnName = "message"
    NotificationCreatedAtColumnName = "created_at"
    RecipientNotificationIDColumnName = "notification_id"
    RecipientUserIDColumnName = "user_id"
    RecipientIsReadColumnName = "is_read"
)