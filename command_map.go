package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)


type PokeMap struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config) error {
	var res *http.Response
	var err error

	if len(cfg.next_map) > 0 {
		res, err = http.Get(cfg.next_map)
	} else {
		res, err = http.Get("https://pokeapi.co/api/v2/location-area/")
	}

	if err != nil {
		fmt.Println("Error accessing pokedex api")
		return err
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()

	if err != nil {
		fmt.Println("Error reading pokedex api response")
		return err
	}

	// fmt.Printf("res: %s", body)
	poke_map := PokeMap{}
	err = json.Unmarshal(body, &poke_map)
	if err != nil {
		return err
	}
	for _, v := range poke_map.Results {
		fmt.Println(v.Name)
	}
	// fmt.Println(poke_map.Next)
	cfg.next_map = poke_map.Next
	cfg.prev_map = poke_map.Previous
	
	return nil
}

func commandMapb(cfg *config) error {
	var res *http.Response
	var err error

	if len(cfg.prev_map) > 0 {
		res, err = http.Get(cfg.prev_map)
	} else {
		res, err = http.Get("https://pokeapi.co/api/v2/location-area/")
	}

	body, err := io.ReadAll(res.Body)
	res.Body.Close()

	if err != nil {
		fmt.Println("Error reading pokedex api response")
		return err
	}

	// fmt.Printf("res: %s", body)
	poke_map := PokeMap{}
	err = json.Unmarshal(body, &poke_map)
	if err != nil {
		return err
	}
	for _, v := range poke_map.Results {
		fmt.Println(v.Name)
	}
	// fmt.Println(poke_map.Next)
	cfg.next_map = poke_map.Next
	cfg.prev_map = poke_map.Previous

	
	return nil
}
