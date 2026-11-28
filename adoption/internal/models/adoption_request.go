package models

import "time"

type AdoptionRequest struct {
    ID int64
    AnimalID int64
    UserID int64
    ContactPhone string
    Housing string // условия проживания
    PetExperience string
    Status string
    CreatedAt time.Time
}
// статусы для заявок
const (
    RequestStatusPending = "pending"
    RequestStatusApproved = "approved"
    RequestStatusRejected = "rejected"
)

type ApplicationStats struct {
    Total int64
    Pending int64
    Approved int64
    Rejected int64
}