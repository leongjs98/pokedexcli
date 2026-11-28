package main

func main() {
	cfg := config{
		commandRegistry: initCommands(),
	}

	startRepl(&cfg)
}
