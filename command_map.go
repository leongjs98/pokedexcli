package main

import (
	"fmt"

	"github.com/leongjs98/pokedexcli/internal"
)

func commandMap(cfg *config) error {
	err := getMap(cfg, cfg.Next)
	if err != nil {
		return err
	}
	return nil
}

func commandMapb(cfg *config) error {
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

func getMap(cfg *config, uri string) error {
	locationAreasRes, err := internal.ListLocationAreas(uri)
	if err != nil {
		return err
	}
	if locationAreasRes.Next != nil {
		cfg.Next = *locationAreasRes.Next
	} else {
		cfg.Next = ""
	}
	if locationAreasRes.Previous != nil {
		cfg.Previous = *locationAreasRes.Previous
	}

	for _, locArea := range locationAreasRes.Results {
		fmt.Println(locArea.Name)
	}
	return nil
}
