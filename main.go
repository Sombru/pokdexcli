package main


// import "fmt"

func main() {
	cfg := config {
		commands: map[string]cliCommand {
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Print help text",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Print 20 pokemon maps",
				callback:    commandMap,
			},
			"mapb": {
				name:        "map",
				description: "Print 20 previous pokemon maps",
				callback:    commandMapb,
			},
		},

	}

	startRepl(&cfg)
	
}