package main

import (
	"time"

	"github.com/leongjs98/pokedexcli/internal"
)

func main() {
	cfg := config{
		commandRegistry: getCommands(),
		Next:            "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
		Previous:        "",
		Cache:           internal.NewCache(5 * time.Minute),
		Pokedex:         map[string]internal.Pokemon{},
	}

	startRepl(&cfg)
}
