package controllers

import (
	"guide/helper"
	"guide/services"
	"math"
	"net/http"
	"strconv"
	"strings"
)

type AgentPageData struct {
	Agents      []services.Agent
	CurrentPage int
	TotalPages  int
	Pages       []int
}

func DisplayListAgents(w http.ResponseWriter, r *http.Request) {
	data, statusCode, err := services.GetAllAgents()
	if statusCode != http.StatusOK || err != nil {
		http.Error(w, "Erreur service !", statusCode)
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

	pageData := AgentPageData{
		Agents:      (*data)[start:end],
		CurrentPage: page,
		TotalPages:  totalPages,
		Pages:       pages,
	}

	helper.RenderTemplate(w, r, "list_agents", pageData)
}

func DisplaySearchAgents(w http.ResponseWriter, r *http.Request) {
	query := r.FormValue("query")

	query = strings.TrimSpace(strings.ToLower(query))

	if query == "" {
		http.Redirect(w, r, "/agents/list", http.StatusMovedPermanently)
		return
	}

	data, statusCode, err := services.GetAllAgents()
	if statusCode != http.StatusOK || err != nil {
		http.Error(w, "Problème avec l'API", statusCode)
		return
	}

	searchList := []services.Agent{}
	for _, agent := range *data {
		if strings.Contains(strings.ToLower(agent.DisplayName), query) {
			searchList = append(searchList, agent)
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

	pageData := AgentPageData{
		Agents:      searchList[start:end],
		CurrentPage: page,
		TotalPages:  totalPages,
		Pages:       pages,
	}

	helper.RenderTemplate(w, r, "list_agents", pageData)
}
