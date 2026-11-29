package models

type UserProfile struct {
	ID int64
	FullName string
	Email string
	Phone *string
	Role string
}

type UserProfileWithStats struct {
    Profile *UserProfile
    Stats *ApplicationStats
}