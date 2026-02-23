package handlers

import (
	"encoding/json"

	"log"
	"math/rand"
	"net/http"
	"fmt"
	"mypokepack/models"
)

func OpenPackHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("username")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	var userID int
	row := Db.QueryRow(`SELECT id FROM users WHERE username = ?`, cookie.Value)
	err = row.Scan(&userID)
	if err != nil {
		log.Println(err)
		return
	}

	for i := 0; i < 3; i++ {
		id := rand.Intn(151) + 1

		resp, err := http.Get(fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%d", id))
		if err != nil {
			log.Fatal(err)
		}
		defer resp.Body.Close()

		var pokemon models.Pokemon
		json.NewDecoder(resp.Body).Decode(&pokemon)

		types := ""
		for _, t := range pokemon.Types {
			types += t.Type.Name + " "
		}

		_, err = Db.Exec(`INSERT INTO cards (user_id, pokemon_id, pokemon_name, pokemon_types, pokemon_image) VALUES (?, ?, ?, ?, ?)`,
			userID, pokemon.ID, pokemon.Name, types, pokemon.Sprites.FrontDefault)
		if err != nil {
			log.Println(err)
		}
	}

	http.Redirect(w, r, "/dashboard", http.StatusFound)
}