package main

import (
	"errors"
	"fmt"
)

func commandMap(cfg *config) error {
	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.next_map)
	if err != nil {
		return err
	}

	cfg.next_map = locationsResp.Next
	cfg.prev_map = locationsResp.Previous
	

	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(cfg *config) error {
	if cfg.prev_map == "" {
		return errors.New("you're on the first page")
	}

	locationResp, err := cfg.pokeapiClient.ListLocations(cfg.prev_map)
	if err != nil {
		return err
	}

	cfg.next_map = locationResp.Next
	cfg.prev_map = locationResp.Previous

	for _, loc := range locationResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}