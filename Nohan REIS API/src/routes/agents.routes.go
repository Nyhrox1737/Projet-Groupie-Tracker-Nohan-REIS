package routes

import (
	"guide/controllers"
	"net/http"
)

func InitAgentRoutes(router *http.ServeMux) {
	router.HandleFunc("/", controllers.DisplayListAgents)

	router.HandleFunc("/agents/list", controllers.DisplayListAgents)
	router.HandleFunc("/agents/search", controllers.DisplaySearchAgents)
}
