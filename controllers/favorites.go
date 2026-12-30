package controllers

import (
	"datadex/api"
	"datadex/helpers"
	"datadex/services"
	"net/http"
)

func PageFavoris(w http.ResponseWriter, r *http.Request) {
	noms, err := services.LireFavoris()
	if err != nil {
		afficherErreur(w, err)
		return
	}
	liste, err := api.GetAllBreach()
	if err != nil {
		afficherErreur(w, err)
		return
	}
	favoris := services.FiltrerFavoris(noms, liste)
	donnees := map[string]any{"Favoris": favoris}
	helpers.Afficher(w, "favorites.html", http.StatusOK, donnees)
}
