package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c Client) ShowPokemon(pokemon string) (RespShowPokemon, error) {
	url := baseURL + "/pokemon/" + pokemon
	var err error

	res_data, ok := c.cache.Get(url)
	if ok {
		showResp := RespShowPokemon{}
		err = json.Unmarshal(res_data, &showResp)
		if err != nil {
			return RespShowPokemon{}, err
		}
		return showResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespShowPokemon{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespShowPokemon{}, err
	}	
	defer resp.Body.Close()
	
	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespShowPokemon{}, err
	}
	
	c.cache.Add(url, dat) // cache miss

	showResp := RespShowPokemon{}
	err = json.Unmarshal(dat, &showResp)
	if err != nil {
		return RespShowPokemon{}, err
	}

	return showResp, nil
}