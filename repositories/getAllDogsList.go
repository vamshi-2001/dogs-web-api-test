package repositories

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var (
	dogsFileMu     sync.Mutex
	ErrDogExists   = errors.New("dog breed already exists")
	ErrDogNotFound = errors.New("dog breed not found")
)

func GetAllDogsList() (map[string][]string, error) {
	dogsFileMu.Lock()
	defer dogsFileMu.Unlock()

	return readDogsList()
}

func CreateDog(breed string, subBreeds []string) error {
	dogsFileMu.Lock()
	defer dogsFileMu.Unlock()

	dogs, err := readDogsList()
	if err != nil {
		return err
	}
	if _, exists := dogs[breed]; exists {
		return ErrDogExists
	}

	dogs[breed] = subBreeds
	return writeDogsList(dogs)
}

func UpdateDog(breed string, newBreed string, subBreeds []string) error {
	dogsFileMu.Lock()
	defer dogsFileMu.Unlock()

	dogs, err := readDogsList()
	if err != nil {
		return err
	}
	if _, exists := dogs[breed]; !exists {
		return ErrDogNotFound
	}
	if breed != newBreed {
		if _, exists := dogs[newBreed]; exists {
			return ErrDogExists
		}
		delete(dogs, breed)
	}

	dogs[newBreed] = subBreeds
	return writeDogsList(dogs)
}

func DeleteDog(breed string) error {
	dogsFileMu.Lock()
	defer dogsFileMu.Unlock()

	dogs, err := readDogsList()
	if err != nil {
		return err
	}
	if _, exists := dogs[breed]; !exists {
		return ErrDogNotFound
	}

	delete(dogs, breed)
	return writeDogsList(dogs)
}

func dogsFilePath() string {
	if path := os.Getenv("DOGS_FILE"); path != "" {
		return path
	}
	return "dogs.json"
}

func readDogsList() (map[string][]string, error) {
	dogsMap := make(map[string][]string)
	data, err := os.ReadFile(dogsFilePath())
	if err != nil {
		return nil, fmt.Errorf("read dogs data: %w", err)
	}

	err = json.Unmarshal(data, &dogsMap)
	if err != nil {
		return nil, fmt.Errorf("decode dogs data: %w", err)
	}
	if dogsMap == nil {
		return nil, errors.New("decode dogs data: expected a JSON object")
	}

	return dogsMap, nil
}

func writeDogsList(dogs map[string][]string) error {
	path := dogsFilePath()
	dir := filepath.Dir(path)
	tempFile, err := os.CreateTemp(dir, ".dogs-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary dogs data file: %w", err)
	}
	tempPath := tempFile.Name()
	defer os.Remove(tempPath)

	encoder := json.NewEncoder(tempFile)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(dogs); err != nil {
		tempFile.Close()
		return fmt.Errorf("encode dogs data: %w", err)
	}
	if err := tempFile.Sync(); err != nil {
		tempFile.Close()
		return fmt.Errorf("sync temporary dogs data file: %w", err)
	}
	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("close temporary dogs data file: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace dogs data file: %w", err)
	}
	return nil
}
