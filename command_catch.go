package main

import (
	"fmt"
	"math/rand"
	"errors"
)

func commandCatch(cfg *config) error {
	if cfg.arg == "" {
		return errors.New("Provide a pokemon to catch")
	}
	showPokemonResp, err := cfg.pokeapiClient.ShowPokemon(cfg.arg)
	if err != nil {
		return err
	}

	fmt.Println("Throwing a Pokeball at " + cfg.arg + "...")
	oportunity := (rand.Int()) % 322
	caught := oportunity > showPokemonResp.BaseExperience
	if caught {
		fmt.Println(cfg.arg + " was caught!")
		cfg.pokedex[cfg.arg] = showPokemonResp
	} else {
		fmt.Println(cfg.arg + " escaped!")
	}
	return nil
}