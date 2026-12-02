package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"

	"github.com/leongjs98/pokedexcli/internal"
)

func commandCatch(cfg *config, args ...string) error {
	pokemon := internal.Pokemon{}
	if len(args) != 1 {
		return fmt.Errorf("catch needs and only accept 1 argument. Pokemon name or their id")
	}
	pokemonName := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	body, err := checkCacheOrCallAPI(cfg, "https://pokeapi.co/api/v2/pokemon/"+pokemonName)
	if err != nil {
		return err
	}
	err = json.Unmarshal(body, &pokemon)
	if err != nil {
		return err
	}

	caught := float64(rand.IntN(100)) > float64(pokemon.BaseExperience)/600*100
	if caught {
		fmt.Println(pokemonName, "was caught!")
		cfg.Pokedex[pokemonName] = pokemon
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Println(pokemonName, "escaped!")
	}

	return nil
}
