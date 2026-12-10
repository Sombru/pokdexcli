package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

)
type config struct {
	commands map[string]cliCommand
	next_map string
	prev_map string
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


	for ;; {
		fmt.Print("Pokedex > ")
		if (!scanner.Scan()) {
			continue
		}
		input := scanner.Text()
		input = cleanInput(input)[0]
		
		command, ok := cfg.commands[input]
		if ok {
			command.callback(cfg)
		} else {
			fmt.Println("Unknown command")
		}
	}
}