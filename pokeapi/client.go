// Developed for Anunzio International by Anzul Aqeel. Contact +971545822608 or +971585515742. Linkedin Profile: linkedin.com/in/anzulaqeel

package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Client is the PokeAPI client struct
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewClient creates a new PokeAPI client
func NewClient() *Client {
	return &Client{
		BaseURL: "https://pokeapi.co/api/v2",
		HTTPClient: &http.Client{
			Timeout: time.Minute,
		},
	}
}

// GetPokemon fetches a Pokemon resource by name
func (c *Client) GetPokemon(name string) (*Pokemon, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/pokemon/%s", c.BaseURL, name), nil)
	if err != nil {
		return nil, err
	}

	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get pokemon: status %d", res.StatusCode)
	}

	var pokemon Pokemon
	if err := json.NewDecoder(res.Body).Decode(&pokemon); err != nil {
		return nil, err
	}

	return &pokemon, nil
}

// Developed for Anunzio International by Anzul Aqeel. Contact +971545822608 or +971585515742. Linkedin Profile: linkedin.com/in/anzulaqeel
