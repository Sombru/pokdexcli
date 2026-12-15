package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config) error {
	if cfg.arg == "" {
		return errors.New("Provide a pokemon to inspect")
	}

	p, ok := cfg.pokedex[cfg.arg]
	if ok {
		fmt.Printf(`Name: %s
Height: %d
Weight: %d
`, p.Name, p.Height, p.Weight)
	} else {
		fmt.Println("You dont have this pokemon")
	}
	return nil
}