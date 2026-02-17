package routes

import (
	"guide/controllers"
	"net/http"
)

func InitAboutRoutes(router *http.ServeMux) {
	router.HandleFunc("/about", controllers.DisplayAbout)
}
