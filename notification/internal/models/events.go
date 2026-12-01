package models

type AdoptionEvent struct {
    EventID string
    EventType string
    ApplicationID int64
    AnimalName string
    UserID int64
}

type AnimalEvent struct {
    EventID string
    EventType string
    AnimalID int64
    AnimalName string
    UserIDs []int64
}