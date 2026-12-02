package main

import "fmt"

func commandHelp(cfg *config, args ...string) error {
	fmt.Println(`Welcome to the Pokedex!
Usage:`)

	commands := getCommands()
	for key := range commands {
		fmt.Printf("%s: %s\n", commands[key].name, commands[key].description)
	}
	return nil
}
