package main

import (
	"DogApp/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	routes.DogOperationRoutes(router)

	router.Run(":8080")
}
