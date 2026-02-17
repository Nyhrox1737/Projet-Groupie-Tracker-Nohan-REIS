package controllers

import (
	"guide/helper"
	"net/http"
)

func DisplayAbout(w http.ResponseWriter, r *http.Request) {
	helper.RenderTemplate(w, r, "about", nil)
}
