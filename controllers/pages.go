package controllers

import (
	"net/http"

	"datadex/helpers"
)

func PageAccueil(w http.ResponseWriter, r *http.Request) {
	helpers.Afficher(w, "index.html", http.StatusOK, nil)
}

func PageAPropos(w http.ResponseWriter, r *http.Request) {
	helpers.Afficher(w, "about.html", http.StatusOK, nil)
}
