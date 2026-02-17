package routes

import (
	"guide/controllers"
	"net/http"
)

func InitWeaponRoutes(router *http.ServeMux) {
	router.HandleFunc("/weapons/list", controllers.DisplayListWeapons)
	router.HandleFunc("/weapons/search", controllers.DisplaySearchWeapons)
	router.HandleFunc("/weapons/filter", controllers.DisplayFilterWeapons)
}
