package main

import "github.com/Sombru/pokedexcli/internal/pokeapi"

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
				name:        "mapb",
				description: "Print 20 previous pokemon maps",
				callback:    commandMapb,
			},
			"explore" : {
				name: "explore",
				description: "Explore selected pokemon area",
				callback: commandExpolre,
			},
			"catch" : {
				name: "catch",
				description: "Catch the pokemon",
				callback: commandCatch,
			},
			"inspect" : {
				name: "inspect",
				description: "Inspect a pokemon",
				callback: commandInspect,
			},
		},
		pokedex: make(map[string]pokeapi.RespShowPokemon),

	}

	startRepl(&cfg)
	
}