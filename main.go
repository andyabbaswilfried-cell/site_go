package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

type Artist struct {
	ID   int
	NAME string
	YEAR int
}

var tpl = template.Must(
	template.ParseFiles("templates/artist.html"))

var tpl_artiste = template.Must(
	template.ParseFiles("templates/artists.html"))

func home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Bonjour le web !")
}

func artist(w http.ResponseWriter, r *http.Request) {
	artists := []Artist{
		{1, "Queen", 1970},
		{2, "Daft Punk", 1993},
	}
	w.Header().Set("Content-Type",
"text/html; charset=utf-8")
	tpl_artiste.Execute(w, artists)
}

func show(w http.ResponseWriter, r *http.Request) {
	artists := []Artist{
		{1, "Queen", 1970},
		{2, "Daft Punk", 1993},
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid artist ID", http.StatusBadRequest)
		return
	}

	for _, artisteSearched := range artists {
		if artisteSearched.ID == id {
			w.Header().Set("Content-Type",
"text/html; charset=utf-8")
			tpl.Execute(w, artisteSearched)
			return
		}
	}

	http.Error(w, "Artist not found", http.StatusNotFound)
}
func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/artists", artist)
	http.HandleFunc("/artists/{id}", show)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
