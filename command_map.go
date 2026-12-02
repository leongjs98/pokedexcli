package main

import (
	"encoding/json"
	"fmt"

	"github.com/leongjs98/pokedexcli/internal"
)

func commandMap(cfg *config, args ...string) error {
	err := getMap(cfg, cfg.Next)
	if err != nil {
		return err
	}
	return nil
}

func commandMapb(cfg *config, args ...string) error {
	if cfg.Previous == "" {
		fmt.Println("You're on the first page")
		return nil
	}
	err := getMap(cfg, cfg.Previous)
	if err != nil {
		return err
	}
	return nil
}

func getMap(cfg *config, uri string) (err error) {
	results := internal.LocationAreaResult{}
	body, err := checkCacheOrCallAPI(cfg, uri)
	if err != nil {
		return err
	}

	err = json.Unmarshal(body, &results)
	if err != nil {
		return err
	}

	if results.Next != nil {
		cfg.Next = *results.Next
	} else {
		cfg.Next = ""
	}
	if results.Previous != nil {
		cfg.Previous = *results.Previous
	} else {
		cfg.Previous = ""
	}

	for _, locArea := range results.Results {
		fmt.Println(locArea.Name)
	}
	return nil
}
