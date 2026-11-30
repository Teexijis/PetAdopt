package models

type ApproveRequestResult struct {
    AnimalID int64
    AnimalName string
    ApprovedUserID int64
    RejectedUserIDs []int64
}