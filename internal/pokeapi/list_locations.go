package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"time"
	"github.com/Sombru/pokedexcli/internal/pokecache"
)

// ListLocations -
func (c Client) ListLocations(pageURL string) (RespShallowLocations, error) {
	url := baseURL + "/location-area"
	if pageURL != "" {
		url = pageURL
	}
	cache := pokecache.NewCache(5 * time.Minute)
	req_url := url
	var err error
	
	resp_data, ok := cache.Get(req_url)
	if ok { // cache hit
		locationsResp := RespShallowLocations{}
		err = json.Unmarshal(resp_data, &locationsResp)
		if err != nil {
			return RespShallowLocations{}, err
		}
		return locationsResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespShallowLocations{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespShallowLocations{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return RespShallowLocations{}, err
	}
	cache.Add(url, dat) // cache miss

	locationsResp := RespShallowLocations{}
	err = json.Unmarshal(dat, &locationsResp)
	if err != nil {
		return RespShallowLocations{}, err
	}

	return locationsResp, nil
}

