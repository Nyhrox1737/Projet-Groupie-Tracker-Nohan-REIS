package controllers

import (
	"guide/helper"
	"guide/services"
	"net/http"
)

func AddToFavorites(w http.ResponseWriter, r *http.Request) {
	uuid := r.FormValue("uuid")
	favType := r.FormValue("type")
	name := r.FormValue("name")
	icon := r.FormValue("icon")

	fav := services.Favorite{
		Uuid: uuid,
		Type: favType,
		Name: name,
		Icon: icon,
	}

	err := services.AddFavorite(fav)
	if err != nil {
		http.Error(w, "Impossible d'ajouter aux favoris", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}

func RemoveFromFavorites(w http.ResponseWriter, r *http.Request) {
	uuid := r.FormValue("uuid")

	err := services.RemoveFavorite(uuid)
	if err != nil {
		http.Error(w, "Erreur lors de la suppression", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/favorites/list", http.StatusSeeOther)
}

func DisplayFavorites(w http.ResponseWriter, r *http.Request) {
	favorites, err := services.LoadFavorites()
	if err != nil {
		http.Error(w, "Erreur de chargement", http.StatusInternalServerError)
		return
	}

	helper.RenderTemplate(w, r, "favorites", favorites)
}
