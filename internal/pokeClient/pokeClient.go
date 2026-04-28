package pokeClient

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/shimekukuri/pokedex/internal/pokecache"
)

const baseUrl = "https://pokeapi.co/api/v2/"

type pokeEndpoint string

const (
	LOCATIONAREA pokeEndpoint = "location-area"
	POKEMON      pokeEndpoint = "pokemon"
)

type PokeClient struct {
	client *http.Client
	cache  *pokecache.Cache
}

type Pagination struct {
	Limit  int
	Offset int
}

func (this *PokeClient) Pokemon(pokemon string) (PokemonDTO, error) {
	var url string = baseUrl + string(POKEMON) + "/" + pokemon
	var p PokemonDTO

	cache, ok := this.cache.Get(url)
	if ok {
		err := json.Unmarshal(cache.Value, &p)
		return p, err
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return p, err
	}

	res, err := this.client.Do(req)
	if err != nil {
		return p, err
	}
	defer res.Body.Close()

	b, err := io.ReadAll(res.Body)
	if err != nil {
		return p, err
	}

	err = json.Unmarshal(b, &p)
	if err != nil {
		return p, err
	}

	this.cache.Add(url, b)

	return p, nil
}

func (this *PokeClient) LocationAreas(ctx *Pagination) (LocationAreas, error) {
	var limit int = 20
	var offset int = 0
	if ctx != nil {
		limit = ctx.Limit
		offset = ctx.Offset
	}

	locationAreas := LocationAreas{}
	var url string = baseUrl + string(LOCATIONAREA) + fmt.Sprintf("?limit=%d&offset=%d", limit, offset)
	cached, ok := this.cache.Get(url)
	if ok {
		err := json.Unmarshal(cached.Value, &locationAreas)
		return locationAreas, err
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreas{}, err
	}

	res, err := this.client.Do(req)
	if err != nil {
		return LocationAreas{}, err
	}
	defer res.Body.Close()

	b, err := io.ReadAll(res.Body)
	if err != nil {
		return locationAreas, err
	}

	err = json.Unmarshal(b, &locationAreas)
	if err != nil {
		return locationAreas, err
	}
	this.cache.Add(url, b)

	return locationAreas, nil
}

func (this *PokeClient) LocationArea(search string) (LocationArea, error) {
	var la LocationArea

	if len(search) == 0 {
		return la, fmt.Errorf("Search String Empty")
	}
	var url = baseUrl + string(LOCATIONAREA) + "/" + search

	entry, ok := this.cache.Get(url)
	if ok {
		err := json.Unmarshal(entry.Value, &la)
		if err != nil {
			return LocationArea{}, err
		}
		return la, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return la, err
	}
	res, err := this.client.Do(req)
	if err != nil {
		return la, err
	}
	defer res.Body.Close()

	b, err := io.ReadAll(res.Body)
	if err != nil {
		return la, err
	}

	err = json.Unmarshal(b, &la)
	if err != nil {
		return LocationArea{}, err
	}

	this.cache.Add(url, b)

	return la, nil
}

func NewPokeClient() PokeClient {
	client := &http.Client{}
	cache := pokecache.NewCache(time.Second * 5)
	pokeClient := PokeClient{
		client: client,
		cache:  &cache,
	}

	return pokeClient
}
