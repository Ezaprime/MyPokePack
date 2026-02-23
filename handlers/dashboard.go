package handlers

import (
	"html/template"
	"log"
	"net/http"
	"mypokepack/models"
)

type DashboardData struct {
	Cards []models.Card
	Total int
}

func DashboardHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("username")
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	username := cookie.Value

	var userID int
	row := Db.QueryRow(`SELECT id FROM users WHERE username = ?`, username)
	err = row.Scan(&userID)
	if err != nil {
		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	rows, err := Db.Query(`SELECT id, pokemon_name, pokemon_types, pokemon_image FROM cards WHERE user_id = ?`, userID)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	var cards []models.Card

	for rows.Next() {
		var c models.Card
		err := rows.Scan(&c.ID, &c.PokemonName, &c.PokemonTypes, &c.PokemonImage)
		if err != nil {
			panic(err)
		}
		cards = append(cards, c)
	}

	data := DashboardData{
		Cards: cards,
		Total: len(cards),
	}

	tmpl, err := template.ParseFiles("templates/dashboard.html")
	if err != nil {
		log.Fatal(err)
	}
	tmpl.Execute(w, data)
}