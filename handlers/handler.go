package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"

	"DogApp/repositories"
	"DogApp/service"

	"github.com/gin-gonic/gin"
)

type dogRequest struct {
	Breed     string   `json:"breed"`
	SubBreeds []string `json:"sub_breeds"`
}

func GetAllDogsList(c *gin.Context) {
	data, err := service.GetAllDogsList()
	if err != nil {
		log.Printf("failed to read dogs data: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"Message": "Failed to get dogs list"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"Result": data})
}

func CreateDog(c *gin.Context) {
	var request dogRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Message": "Invalid JSON request"})
		return
	}
	normalizeDogRequest(&request)
	if err := service.CreateDog(request.Breed, request.SubBreeds); err != nil {
		writeDogError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"Result": request})
}

func UpdateDog(c *gin.Context) {
	var request dogRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"Message": "Invalid JSON request"})
		return
	}
	normalizeDogRequest(&request)
	if err := service.UpdateDog(c.Param("breed"), request.Breed, request.SubBreeds); err != nil {
		writeDogError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"Result": request})
}

func DeleteDog(c *gin.Context) {
	if err := service.DeleteDog(c.Param("breed")); err != nil {
		writeDogError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func writeDogError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidDog):
		c.JSON(http.StatusBadRequest, gin.H{"Message": err.Error()})
	case errors.Is(err, repositories.ErrDogExists):
		c.JSON(http.StatusConflict, gin.H{"Message": err.Error()})
	case errors.Is(err, repositories.ErrDogNotFound):
		c.JSON(http.StatusNotFound, gin.H{"Message": err.Error()})
	default:
		log.Printf("failed to persist dogs data: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"Message": "Failed to persist dogs data"})
	}
}

func normalizeDogRequest(request *dogRequest) {
	request.Breed = strings.TrimSpace(request.Breed)
	if request.SubBreeds == nil {
		request.SubBreeds = []string{}
	}
	for i := range request.SubBreeds {
		request.SubBreeds[i] = strings.TrimSpace(request.SubBreeds[i])
	}
}
