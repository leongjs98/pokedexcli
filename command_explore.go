package main

import (
	"encoding/json"
	"fmt"

	"github.com/leongjs98/pokedexcli/internal"
)

func commandExplore(cfg *config, args ...string) error {
	locationAreaPokemon := internal.LocationAreaPokemon{}
	if len(args) != 1 {
		return fmt.Errorf("explore needs and only accept 1 argument")
	}
	fmt.Printf("Exploring %s...\n", args[0])
	fmt.Println("Found Pokemon:")
	body, err := checkCacheOrCallAPI(cfg, "https://pokeapi.co/api/v2/location-area/"+args[0])
	if err != nil {
		return err
	}
	err = json.Unmarshal(body, &locationAreaPokemon)
	if err != nil {
		return err
	}
	for _, result := range locationAreaPokemon.Encounters {
		fmt.Println("-", result.Result.Name)
	}
	return nil
}
