package controllers

import (
	"guide/helper"
	"guide/services"
	"math"
	"net/http"
	"strconv"
	"strings"
)

type MapPageData struct {
	Maps        []services.Map
	CurrentPage int
	TotalPages  int
	Pages       []int
}

func DisplayListMaps(w http.ResponseWriter, r *http.Request) {
	data, statusCode, err := services.GetAllMaps()
	if statusCode != http.StatusOK || err != nil {
		http.Error(w, "Erreur API maps", statusCode)
		return
	}

	page, _ := strconv.Atoi(r.FormValue("page"))
	if page < 1 {
		page = 1
	}

	limit := 6
	totalItems := len(*data)
	totalPages := int(math.Ceil(float64(totalItems) / float64(limit)))

	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * limit
	end := start + limit
	if end > totalItems {
		end = totalItems
	}

	pages := []int{}
	for i := 1; i <= totalPages; i++ {
		pages = append(pages, i)
	}

	pageData := MapPageData{
		Maps:        (*data)[start:end],
		CurrentPage: page,
		TotalPages:  totalPages,
		Pages:       pages,
	}

	helper.RenderTemplate(w, r, "list_maps", pageData)
}

func DisplaySearchMaps(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(strings.ToLower(r.FormValue("query")))

	if query == "" {
		http.Redirect(w, r, "/maps/list", http.StatusMovedPermanently)
		return
	}

	data, statusCode, err := services.GetAllMaps()
	if statusCode != http.StatusOK || err != nil {
		http.Error(w, "Erreur service !", statusCode)
		return
	}

	searchList := []services.Map{}
	for _, m := range *data {
		if strings.Contains(strings.ToLower(m.DisplayName), query) {
			searchList = append(searchList, m)
		}
	}

	page, _ := strconv.Atoi(r.FormValue("page"))
	if page < 1 {
		page = 1
	}

	limit := 6
	totalItems := len(searchList)
	totalPages := int(math.Ceil(float64(totalItems) / float64(limit)))
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * limit
	end := start + limit
	if end > totalItems {
		end = totalItems
	}

	pages := []int{}
	for i := 1; i <= totalPages; i++ {
		pages = append(pages, i)
	}

	pageData := MapPageData{
		Maps:        searchList[start:end],
		CurrentPage: page,
		TotalPages:  totalPages,
		Pages:       pages,
	}

	helper.RenderTemplate(w, r, "list_maps", pageData)
}
