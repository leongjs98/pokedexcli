package internal

type LocationAreaPokemon struct {
	Encounters []struct {
		Result struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

