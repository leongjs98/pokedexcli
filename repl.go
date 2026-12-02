package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/leongjs98/pokedexcli/internal"
)

type config struct {
	commandRegistry map[string]cliCommand
	Next            string
	Previous        string
	Cache           *internal.Cache
	Pokedex         map[string]internal.Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func cleanInput(text string) []string {
	return strings.Fields(text)
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		for scanner.Scan() {
			words := cleanInput(scanner.Text())
			command := strings.ToLower(words[0])
			if cmd, ok := cfg.commandRegistry[command]; ok {
				err := cmd.callback(cfg, words[1:]...)
				if err != nil {
					fmt.Println(err)
				}
			} else {
				fmt.Println("Unknown command")
			}
			break
		}
	}
}

func checkCacheOrCallAPI(cfg *config, uri string) (body []byte, err error) {
	body, cacheHit := cfg.Cache.Get(uri)
	if cacheHit {
		fmt.Println("-------- cache hit! --------", uri)
	} else {
		fmt.Println("------- cache missed :( -------", uri)
		body, err = internal.CallPokeAPI(uri)
		if err != nil {
			return nil, err
		}
		cfg.Cache.Add(uri, body)
	}
	return body, nil
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "\nDisplay a help message\n",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "\nExit the Pokedex\n",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "\nDisplay 20 location areas (subsequent call displays the next 20)\n",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "\nDisplay the previous 20 location areas\n",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "\nTake the name of a location area as an argument\nDisplay the names of all Pokémon found in that area\n",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "\nTake the name of a Pokemon as an argument\nCatch Pokemon and adds them to the Pokedex\n",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "\nTake the name of a Pokemon as an argument\nPrint the name, height, weight, stats and type(s) of the Pokemon\n",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Prints a list of all the names of the Pokemon the user has caught\n",
			callback:    commandPokedex,
		},
	}
}
