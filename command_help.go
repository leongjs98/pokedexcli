package main

import "fmt"

func commandHelp() error {
	fmt.Println(`Welcome to the Pokedex!
Usage:
`)

	commands := initCommands()
	for key := range commands {
		fmt.Printf("%s: %s\n", commands[key].name, commands[key].description)
	}
	return nil
}
