package routes

import (
	"net/http"
)

func MainRouter() *http.ServeMux {

	mainRouter := http.NewServeMux()

	InitAgentRoutes(mainRouter)
	InitMapRoutes(mainRouter)
	InitWeaponRoutes(mainRouter)
	InitFavoriteRoutes(mainRouter)
	InitAboutRoutes(mainRouter)

	fileServerHandler := http.FileServer(http.Dir("../assets"))
	mainRouter.Handle("/static/", http.StripPrefix("/static/", fileServerHandler))

	return mainRouter
}
