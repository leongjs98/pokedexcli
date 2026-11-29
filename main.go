package main

func main() {
	cfg := config{
		commandRegistry: getCommands(),
		Next:            "",
		Previous:        "",
	}

	startRepl(&cfg)
}
