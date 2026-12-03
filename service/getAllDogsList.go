package service

import (
	"errors"
	"fmt"
	"strings"

	"DogApp/repositories"
)

var ErrInvalidDog = errors.New("invalid dog data")

func GetAllDogsList() (map[string][]string, error) {
	return repositories.GetAllDogsList()
}

func CreateDog(breed string, subBreeds []string) error {
	breed, subBreeds, err := validateDog(breed, subBreeds)
	if err != nil {
		return err
	}
	return repositories.CreateDog(breed, subBreeds)
}

func UpdateDog(breed string, newBreed string, subBreeds []string) error {
	breed = strings.TrimSpace(breed)
	if breed == "" {
		return fmt.Errorf("%w: breed is required", ErrInvalidDog)
	}
	newBreed, subBreeds, err := validateDog(newBreed, subBreeds)
	if err != nil {
		return err
	}
	return repositories.UpdateDog(breed, newBreed, subBreeds)
}

func DeleteDog(breed string) error {
	breed = strings.TrimSpace(breed)
	if breed == "" {
		return fmt.Errorf("%w: breed is required", ErrInvalidDog)
	}
	return repositories.DeleteDog(breed)
}

func validateDog(breed string, subBreeds []string) (string, []string, error) {
	breed = strings.TrimSpace(breed)
	if breed == "" {
		return "", nil, fmt.Errorf("%w: breed is required", ErrInvalidDog)
	}
	if subBreeds == nil {
		subBreeds = []string{}
	}
	for i, subBreed := range subBreeds {
		subBreeds[i] = strings.TrimSpace(subBreed)
		if subBreeds[i] == "" {
			return "", nil, fmt.Errorf("%w: sub-breeds cannot be empty", ErrInvalidDog)
		}
	}
	return breed, subBreeds, nil
}
