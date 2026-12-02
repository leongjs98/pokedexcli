package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	fmt.Println("Your Pokedex:")

	if len(cfg.Pokedex) == 0 {
		fmt.Println("Your Pokedex is empty. Try catch some Pokemons first.")
	}

	for name := range cfg.Pokedex {
		fmt.Println(" -", name)
	}

	return nil
}
