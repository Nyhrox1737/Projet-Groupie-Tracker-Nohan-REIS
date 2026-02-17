package routes

import (
	"guide/controllers"
	"net/http"
)

func InitFavoriteRoutes(router *http.ServeMux) {
	router.HandleFunc("/favorites/list", controllers.DisplayFavorites)
	router.HandleFunc("/favorites/add", controllers.AddToFavorites)
	router.HandleFunc("/favorites/remove", controllers.RemoveFromFavorites)
}
