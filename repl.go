package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}


func cleanInput(text string) []string {
	text = strings.ToLower(text)
	return strings.Fields(text)
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := map[string]cliCommand {
	    "exit": {
	        name:        "exit",
	        description: "Exit the Pokedex",
	        callback:    commandExit,
	    },
		"help": {
	        name:        "help",
	        description: "Help message",
	        callback:    commandHelp,
	    },
	}

	for ;; {
		fmt.Print("Pokedex > ")
		if (!scanner.Scan()) {
			continue
		}
		input := scanner.Text()
		input = cleanInput(input)[0]
		
		command, ok := commands[input]
		if !ok {
			fmt.Println("Unknown command")
		} else {
			command.callback()
		}
	}
}