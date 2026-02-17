package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Agent struct {
	Uuid        string `json:"uuid"`
	DisplayName string `json:"displayName"`
	Description string `json:"description"`
	DisplayIcon string `json:"displayIcon"`
	Abilities   []struct {
		Slot        string `json:"slot"`
		DisplayName string `json:"displayName"`
		DisplayIcon string `json:"displayIcon"`
	} `json:"abilities"`
}

type AgentResponse struct {
	Status int     `json:"status"`
	Data   []Agent `json:"data"`
}

func GetAllAgents() (*[]Agent, int, error) {

	_client := http.Client{
		Timeout: time.Second * 10,
	}

	request, requestErr := http.NewRequest(http.MethodGet, "https://valorant-api.com/v1/agents?isPlayableCharacter=true", nil)
	if requestErr != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("Erreur preparation - %s", requestErr.Error())
	}

	response, responseErr := _client.Do(request)
	if responseErr != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("Erreur envois - %s", responseErr.Error())
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, response.StatusCode, fmt.Errorf("Erreur response - %s", response.Status)
	}

	var payload AgentResponse

	decodeErr := json.NewDecoder(response.Body).Decode(&payload)
	if decodeErr != nil {
		return nil, http.StatusInternalServerError, fmt.Errorf("Erreur decode - %s", decodeErr.Error())
	}

	return &payload.Data, response.StatusCode, nil
}
