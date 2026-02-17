package main

import (
	"fmt"
	"guide/helper"
	"guide/routes"
	"net/http"
)

func main() {
	helper.Load()

	serveRouter := routes.MainRouter()

	fmt.Println("Site lancé sur : http://localhost:8080")

	err := http.ListenAndServe(":8080", serveRouter)
	if err != nil {
		fmt.Println("Erreur au lancement :", err)
	}
}
