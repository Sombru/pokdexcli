package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/Sombru/pokedexcli/internal/pokecache"
)

func (c Client) ListPokemons(area string) (RespLocationPokemons, error) {
	url := baseURL + "/location-area/" + area
	cache := pokecache.NewCache(5 * time.Minute)
	var err error

	resp_data, ok := cache.Get(url)
	if ok {
		pokemonsResp := RespLocationPokemons{}
		err := json.Unmarshal(resp_data, &pokemonsResp)
		if err != nil {
			return	RespLocationPokemons{}, err
		}
		return pokemonsResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespLocationPokemons{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespLocationPokemons{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespLocationPokemons{}, err
	}
	cache.Add(url, dat) // cache miss
	pokemonsResp := RespLocationPokemons{}
	err = json.Unmarshal(dat, &pokemonsResp)
	if err != nil {
		return RespLocationPokemons{}, err
	}

	return pokemonsResp, nil
}