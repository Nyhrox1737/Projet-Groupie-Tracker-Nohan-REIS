package routes

import (
	"guide/controllers"
	"net/http"
)

func InitMapRoutes(router *http.ServeMux) {
	router.HandleFunc("/maps/list", controllers.DisplayListMaps)
	router.HandleFunc("/maps/search", controllers.DisplaySearchMaps)
}
