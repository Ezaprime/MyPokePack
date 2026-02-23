package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"html/template"

	"golang.org/x/crypto/bcrypt"
)

var Db *sql.DB

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")

		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 14)
		if err != nil {
			log.Fatal(err)
		}

		_, err = Db.Exec(`INSERT INTO users (username, email, password) VALUES (?, ?, ?)`, username, email, string(hashedPassword))
		if err != nil {
			log.Println(err)
			http.Redirect(w, r, "/register", http.StatusFound)
			return
		}

		http.Redirect(w, r, "/login", http.StatusFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/register.html")
	if err != nil {
		log.Fatal(err)
	}
	tmpl.Execute(w, nil)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		email := r.FormValue("email")
		password := r.FormValue("password")

		var id int
		var username string
		var hashedPassword string

		row := Db.QueryRow(`SELECT id, username, password FROM users WHERE email = ?`, email)
		err := row.Scan(&id, &username, &hashedPassword)
		if err != nil {
			log.Println("utilisateur pas trouvé")
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}

		err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
		if err != nil {
			log.Println("mauvais mot de passe")
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}

		cookie := &http.Cookie{
			Name:  "username",
			Value: username,
		}
		http.SetCookie(w, cookie)

		http.Redirect(w, r, "/dashboard", http.StatusFound)
		return
	}

	tmpl, err := template.ParseFiles("templates/login.html")
	if err != nil {
		log.Fatal(err)
	}
	tmpl.Execute(w, nil)
}

func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie := &http.Cookie{
		Name:  "username",
		Value: "",
		MaxAge: -1,
	}
	http.SetCookie(w, cookie)
	http.Redirect(w, r, "/login", http.StatusFound)
}