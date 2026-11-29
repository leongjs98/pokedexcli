package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type config struct {
	commandRegistry map[string]cliCommand
	Next            string
	Previous        string
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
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
				cmd.callback(cfg)
			} else {
				fmt.Println("Unknown command")
			}
			break
		}
	}
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Display a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Displays 20 location areas (subsequent call displays the next 20)",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 location areas",
			callback:    commandMapb,
		},
	}

}
