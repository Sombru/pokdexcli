package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	text = strings.ToLower(text)
	return strings.Fields(text)
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)

	for ;; {
		fmt.Print("Pokedex > ")
		if (!scanner.Scan()) {
			continue
		}
		input := scanner.Text()
		input = cleanInput(input)[0]
		fmt.Println("Your command was:", input)
	}
}