package main

import (
	"log"
	"mypokepack/database"
	"mypokepack/handlers"
	"net/http"
)

func main() {

	log.Println("Demarrage de MyPokePack...")

	db := database.InitDB()
	handlers.Db = db

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	http.HandleFunc("/", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/dashboard", handlers.DashboardHandler)
	http.HandleFunc("/open-pack", handlers.OpenPackHandler)
	http.HandleFunc("/logout", handlers.LogoutHandler)

	log.Println("Serveur sur http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}