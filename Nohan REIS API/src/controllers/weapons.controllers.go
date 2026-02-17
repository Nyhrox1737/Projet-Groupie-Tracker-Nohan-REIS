package controllers

import (
	"fmt"
	"guide/helper"
	"guide/services"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

type WeaponPageData struct {
	Weapons     []services.Weapon
	CurrentPage int
	TotalPages  int
	Pages       []int
}

func DisplayListWeapons(w http.ResponseWriter, r *http.Request) {
	data, statusCode, err := services.GetAllWeapons()
	if statusCode != http.StatusOK || err != nil {
		http.Error(w, fmt.Sprintf("Erreur service - code :%d \n message: %s", statusCode, err.Error()), statusCode)
		return
	}

	page, _ := strconv.Atoi(r.FormValue("page"))
	if page < 1 {
		page = 1
	}

	limit := 10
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

	pageData := WeaponPageData{
		Weapons:     (*data)[start:end],
		CurrentPage: page,
		TotalPages:  totalPages,
		Pages:       pages,
	}

	helper.RenderTemplate(w, r, "list_weapons", pageData)
}

func DisplaySearchWeapons(w http.ResponseWriter, r *http.Request) {
	query := r.FormValue("query")
	query = strings.TrimSpace(strings.ToLower(query))

	if query == "" {
		http.Redirect(w, r, "/weapons/list", http.StatusMovedPermanently)
		return
	}

	data, statusCode, err := services.GetAllWeapons()
	if statusCode != http.StatusOK || err != nil {
		http.Error(w, fmt.Sprintf("Erreur service - %v", err), statusCode)
		return
	}

	searchList := []services.Weapon{}
	for index := 0; index < len(*data); index++ {
		if strings.Contains(strings.ToLower((*data)[index].DisplayName), query) {
			searchList = append(searchList, (*data)[index])
		}
	}

	page, _ := strconv.Atoi(r.FormValue("page"))
	if page < 1 {
		page = 1
	}

	limit := 10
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

	pageData := WeaponPageData{
		Weapons:     searchList[start:end],
		CurrentPage: page,
		TotalPages:  totalPages,
		Pages:       pages,
	}

	helper.RenderTemplate(w, r, "list_weapons", pageData)
}

func DisplayFilterWeapons(w http.ResponseWriter, r *http.Request) {
	categories := r.Form["categories"]
	price, _ := strconv.Atoi(r.FormValue("price"))
	damage, _ := strconv.Atoi(r.FormValue("damage"))

	data, statusCode, err := services.GetAllWeapons()
	if statusCode != http.StatusOK || err != nil {
		http.Error(w, "Erreur lors du filtrage", statusCode)
		return
	}

	filteredList := []services.Weapon{}

	for _, weapon := range *data {
		checkCategory := true
		if len(categories) > 0 {
			checkCategory = slices.ContainsFunc(categories, func(c string) bool {
				return strings.EqualFold(c, weapon.ShopData.CategoryText)
			})
		}

		checkPrice := true
		if price > 0 {
			checkPrice = weapon.ShopData.Cost <= price
		}

		checkDamage := true
		if damage > 0 {
			if len(weapon.WeaponStats.DamageRanges) > 0 {
				checkDamage = weapon.WeaponStats.DamageRanges[0].BodyDamage >= damage
			} else {
				checkDamage = false
			}
		}

		if checkCategory && checkPrice && checkDamage {
			filteredList = append(filteredList, weapon)
		}
	}

	helper.RenderTemplate(w, r, "filter_weapons", filteredList)
}
