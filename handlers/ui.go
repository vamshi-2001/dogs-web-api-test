package handlers

import (
	"embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"strings"

	"DogApp/repositories"
	"DogApp/service"

	"github.com/gin-gonic/gin"
)

//go:embed templates/*.html
var uiTemplateFiles embed.FS

var uiTemplates = template.Must(template.ParseFS(uiTemplateFiles, "templates/*.html"))

type breedView struct {
	Breed     string
	SubBreeds string
}

type breedForm struct {
	Breed        string `form:"breed"`
	CurrentBreed string `form:"current_breed"`
	SubBreeds    string `form:"sub_breeds"`
}

func RegisterUIRoutes(router *gin.Engine) {
	router.SetHTMLTemplate(uiTemplates)
	router.GET("/", DogsPage)
	router.GET("/ui/dogs", DogsListFragment)
	router.POST("/ui/dogs", CreateDogFromUI)
	router.PUT("/ui/dogs", UpdateDogFromUI)
	router.DELETE("/ui/dogs", DeleteDogFromUI)
}

func DogsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{"Page": true})
}

func DogsListFragment(c *gin.Context) {
	dogs, err := service.GetAllDogsList()
	if err != nil {
		log.Printf("failed to read dogs data for UI: %v", err)
		c.HTML(http.StatusInternalServerError, "index.html", gin.H{"Message": "Could not load breeds."})
		return
	}

	breeds := make([]breedView, 0, len(dogs))
	for breed, subBreeds := range dogs {
		breeds = append(breeds, breedView{
			Breed:     breed,
			SubBreeds: strings.Join(subBreeds, ", "),
		})
	}
	c.HTML(http.StatusOK, "index.html", gin.H{"Breeds": breeds})
}

func CreateDogFromUI(c *gin.Context) {
	var form breedForm
	if err := c.ShouldBind(&form); err != nil {
		uiDogError(c, err)
		return
	}
	if err := service.CreateDog(form.Breed, parseSubBreeds(form.SubBreeds)); err != nil {
		uiDogError(c, err)
		return
	}
	uiDogSuccess(c, "Breed added.")
}

func UpdateDogFromUI(c *gin.Context) {
	var form breedForm
	if err := c.ShouldBind(&form); err != nil {
		uiDogError(c, err)
		return
	}
	if err := service.UpdateDog(form.CurrentBreed, form.Breed, parseSubBreeds(form.SubBreeds)); err != nil {
		uiDogError(c, err)
		return
	}
	uiDogSuccess(c, "Breed updated.")
}

func DeleteDogFromUI(c *gin.Context) {
	if err := service.DeleteDog(c.Query("breed")); err != nil {
		uiDogError(c, err)
		return
	}
	uiDogSuccess(c, "Breed deleted.")
}

func uiDogSuccess(c *gin.Context, message string) {
	c.Header("HX-Trigger", "dogsChanged")
	c.HTML(http.StatusOK, "index.html", gin.H{"Message": message})
}

func uiDogError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidDog):
		c.HTML(http.StatusBadRequest, "index.html", gin.H{"Message": err.Error()})
	case errors.Is(err, repositories.ErrDogExists):
		c.HTML(http.StatusConflict, "index.html", gin.H{"Message": err.Error()})
	case errors.Is(err, repositories.ErrDogNotFound):
		c.HTML(http.StatusNotFound, "index.html", gin.H{"Message": err.Error()})
	default:
		log.Printf("UI dog operation failed: %v", err)
		c.HTML(http.StatusInternalServerError, "index.html", gin.H{"Message": "Could not save your changes."})
	}
}

func parseSubBreeds(value string) []string {
	value = strings.TrimSpace(value)
	if value == "" {
		return []string{}
	}
	parts := strings.Split(value, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}
