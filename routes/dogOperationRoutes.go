package routes

import (
	"DogApp/handlers"

	"github.com/gin-gonic/gin"
)

func DogOperationRoutes(router *gin.Engine) {
	handlers.RegisterUIRoutes(router)
	// router.GET("/getAllDogs", handlers.GetAllDogsList)
	// router.GET("/dogs", handlers.GetAllDogsList)
	// router.POST("/dogs", handlers.CreateDog)
	// router.PUT("/dogs/:breed", handlers.UpdateDog)
	// router.DELETE("/dogs/:breed", handlers.DeleteDog)
}
