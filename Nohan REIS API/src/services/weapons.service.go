package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Weapon struct {
	Uuid        string `json:"uuid"`
	DisplayName string `json:"displayName"`
	DisplayIcon string `json:"displayIcon"`
	Category    string `json:"category"`
	ShopData    struct {
		Cost         int    `json:"cost"`
		CategoryText string `json:"categoryText"`
	} `json:"shopData"`
	WeaponStats struct {
		DamageRanges []struct {
			BodyDamage int `json:"bodyDamage"`
		} `json:"damageRanges"`
	} `json:"weaponStats"`
}

type WeaponResponse struct {
	Status int      `json:"status"`
	Data   []Weapon `json:"data"`
}

func GetAllWeapons() (*[]Weapon, int, error) {

	_client := http.Client{
		Timeout: time.Second * 10,
	}

	request, requestErr := http.NewRequest(http.MethodGet, "https://valorant-api.com/v1/weapons", nil)
	if requestErr != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("Erreur preparation - %s", requestErr.Error())
	}

	response, responseErr := _client.Do(request)
	if responseErr != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("Erreur envois - %s", responseErr.Error())
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, response.StatusCode, fmt.Errorf("Erreur code retour - %s", response.Status)
	}

	var payload WeaponResponse

	decodeErr := json.NewDecoder(response.Body).Decode(&payload)
	if decodeErr != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("Erreur de décodage - %s", decodeErr.Error())
	}

	return &payload.Data, response.StatusCode, nil
}
