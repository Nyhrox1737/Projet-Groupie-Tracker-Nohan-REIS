package services

import (
	"encoding/json"
	"os"
)

type Favorite struct {
	Uuid string `json:"uuid"`
	Type string `json:"type"`
	Name string `json:"name"`
	Icon string `json:"icon"`
}

var favoritesFile = "favorites.json"

func LoadFavorites() ([]Favorite, error) {
	if _, err := os.Stat(favoritesFile); os.IsNotExist(err) {
		return []Favorite{}, nil
	}

	data, err := os.ReadFile(favoritesFile)
	if err != nil {
		return nil, err
	}

	var favorites []Favorite
	err = json.Unmarshal(data, &favorites)
	if err != nil {
		return nil, err
	}

	return favorites, nil
}

func SaveFavorites(favorites []Favorite) error {
	data, err := json.MarshalIndent(favorites, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(favoritesFile, data, 0644)
}

func AddFavorite(fav Favorite) error {
	favorites, err := LoadFavorites()
	if err != nil {
		return err
	}

	for _, f := range favorites {
		if f.Uuid == fav.Uuid {
			return nil
		}
	}

	favorites = append(favorites, fav)
	return SaveFavorites(favorites)
}

func RemoveFavorite(uuid string) error {
	favorites, err := LoadFavorites()
	if err != nil {
		return err
	}

	newFavorites := []Favorite{}
	for _, f := range favorites {
		if f.Uuid != uuid {
			newFavorites = append(newFavorites, f)
		}
	}

	return SaveFavorites(newFavorites)
}
