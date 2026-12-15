package main

import (
	"errors"
	"fmt"
)

func commandExpolre(cfg *config) error {
	if cfg.arg == "" {
		return errors.New("Provide a location to explore")
	}

	pokemonsResp, err := cfg.pokeapiClient.ListPokemons(cfg.arg)
	if err != nil {
		return err
	}

	fmt.Println("Exploring" + cfg.arg + "...")

	fmt.Println("Found Pokemon:")
	for _, v := range pokemonsResp.PokemonEncounters {
		fmt.Println("- " + v.Pokemon.Name)
	}
	return nil
}