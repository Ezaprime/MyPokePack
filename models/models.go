package models

type User struct {
    ID        int
	Username  string
	Email     string
	Password  string

}

type Card struct{
	ID    int 
	UserID int
	PokemonID int
	PokemonName string
	PokemonTypes string
	PokemonImage string

}

type Pokemon struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Sprites struct {
		FrontDefault string `json:"front_default"`
	} `json:"sprites"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}
