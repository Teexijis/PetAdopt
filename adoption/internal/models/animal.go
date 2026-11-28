package models

type Animal struct {
    ID int64
    Name string
    Species string
    Breed *string
    AgeMonths int32
    Description string
    Status string
}

// стаутсы для животных
const (
    AnimalStatusAvailable = "available"
    AnimalStatusAdopted = "adopted"
)