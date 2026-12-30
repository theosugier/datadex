package controllers

import (
	"datadex/api"
	"datadex/helpers"
	"datadex/models"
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

func AjouterFavori(w http.ResponseWriter, r *http.Request) {
	nom := r.FormValue("nom")
	if nom == "" {
		afficherErreur(w, models.ErrBadRequest)
		return
	}
	err := services.AjouterFavori(nom)
	if err != nil {
		afficherErreur(w, err)
		return
	}
	http.Redirect(w, r, "/breaches/"+nom, http.StatusSeeOther)
}