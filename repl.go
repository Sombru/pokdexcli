package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Sombru/pokedexcli/internal/pokeapi"
)

type config struct {
	commands map[string]cliCommand
	pokedex map[string]pokeapi.RespShowPokemon
	arg string
	next_map string
	prev_map string
	pokeapiClient    pokeapi.Client
}

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error;
}

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	return strings.Fields(text)
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	cfg.pokeapiClient = pokeapi.NewClient(5 * time.Second, 5 *time.Minute)

	for ;; {
		fmt.Print("Pokedex > ")
		if (!scanner.Scan()) {
			continue
		}
		input := scanner.Text()
		args := cleanInput(input)
		command, ok := cfg.commands[args[0]]
		if len(args) > 1 {
			cfg.arg = args[1]
		}		
		if ok {
			err := command.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
			continue	
		} else {
			fmt.Println("Unknown command")
		}
	}
}