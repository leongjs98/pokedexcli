package main

import (
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) != 1 {
		return fmt.Errorf("catch needs and only accept 1 argument. Pokemon name or their id")
	}
	pokemonName := args[0]

	if info, ok := cfg.Pokedex[pokemonName]; ok {
		fmt.Println("Name:", info.Name)
		fmt.Println("Height:", info.Height)
		fmt.Println("Weight:", info.Weight)

		fmt.Println("Stats:")
		for _, res := range info.Stats {
			fmt.Printf("  - %s: %d\n", res.Stat.Name, res.BaseStat)
		}
		fmt.Println("Types:")
		for _, res := range info.Types {
			fmt.Println("  -", res.Type.Name)
		}
	} else {
		fmt.Println("you have not caught that pokemon")
	}

	return nil
}
