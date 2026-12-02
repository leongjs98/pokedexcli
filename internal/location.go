package internal

type Location struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationAreaResult struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Location
	} `json:"results"`
}
