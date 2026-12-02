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
		},

	}

	startRepl(&cfg)
	
}