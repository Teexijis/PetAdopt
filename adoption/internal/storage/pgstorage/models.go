package pgstorage


const (
	animalsTableName = "animals"

	AnimalIDColumnName          = "id"
	AnimalNameColumnName        = "name"
	AnimalSpeciesColumnName     = "species"
	AnimalBreedColumnName       = "breed"
	AnimalAgeMonthsColumnName   = "age_months"
	AnimalDescriptionColumnName = "description"
	AnimalStatusColumnName      = "status"
)

const (
	requestsTableName = "adoption_requests"

	RequestIDColumnName            = "id"
	RequestAnimalIDColumnName      = "animal_id"
	RequestUserIDColumnName        = "user_id"
	RequestContactPhoneColumnName  = "contact_phone"
	RequestHousingColumnName       = "housing"
	RequestPetExperienceColumnName = "pet_experience"
	RequestStatusColumnName        = "status"
	RequestCreatedAtColumnName     = "created_at"
)
