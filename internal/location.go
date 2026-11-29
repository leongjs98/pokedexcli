package internal

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type Location struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationAreaRes struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Location
	} `json:"results"`
}

func ListLocationAreas(link string) (LocationAreaRes, error) {
	url := "https://pokeapi.co/api/v2/location-area/"
	if link != "" {
		url = link
	}
	res, err := http.Get(url)
	if err != nil {
		log.Fatal(err)
	}
	body, err := io.ReadAll(res.Body)
	res.Body.Close()

	if err != nil {
		return LocationAreaRes{}, err
	}
	if res.StatusCode > 299 {
		return LocationAreaRes{}, fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}

	locAreas := LocationAreaRes{}
	err = json.Unmarshal(body, &locAreas)

	if err != nil {
		return LocationAreaRes{}, err
	}

	return locAreas, nil
}
