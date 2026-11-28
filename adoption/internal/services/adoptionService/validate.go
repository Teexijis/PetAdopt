package adoptionService

import (
    "errors"
    "strings"
	"unicode/utf8"
    "github.com/Teexijis/PetAdopt/adoption/internal/models"
)

func (service *AdoptionService) validateAnimal(animal *models.Animal) error {
    name := strings.TrimSpace(animal.Name)
    nameLen := utf8.RuneCountInString(name)
    if nameLen == 0 || nameLen > 100 {
        return errors.New("имя не должно быть пустым и не должно превышать 100 символов")
    }

	spec := strings.TrimSpace(animal.Species)
	specLen := utf8.RuneCountInString(spec)
    if specLen == 0 || specLen > 50 {
        return errors.New("вид животного не должен превышать 50 символов и не должен быть пустым")
    }

	if animal.Breed != nil {
		breed := strings.TrimSpace(*animal.Breed)
		breedLen := utf8.RuneCountInString(breed)
		if breedLen > 100 {
			return errors.New("порода животного не должна превышать 100 символов")
		}
	}

    if animal.AgeMonths < 0 {
        return errors.New("возраст животного не может быть отрицательным")
    }
    return nil
}

func (service *AdoptionService) validateRequest(request *models.AdoptionRequest) error {
    if !isValidPhone(request.ContactPhone) {
        return errors.New("некорректный номер телефона")
    }

    if strings.TrimSpace(request.Housing) == "" {
        return errors.New("необходимо указать условия проживания")
    }

    if strings.TrimSpace(request.PetExperience) == "" {
        return errors.New("необходимо указать опыт содержания животных")
    }

    return nil
}

func isValidPhone(phone string) bool {
	phone = strings.TrimPrefix(phone, "+")

	if len(phone) == 0 || len(phone) > 15 {
		return false
	}

	for _, char := range phone {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}