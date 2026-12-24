package controllers

import (
	"errors"
	"log"
	"net/http"

	"datadex/api"
	"datadex/helpers"
	"datadex/models"
	"datadex/services"
)

func PageCollection(w http.ResponseWriter, r *http.Request) {
	liste, err := api.GetAllBreach()
	if err != nil {
		afficherErreur(w, err)
		return
	}
	allTypes, err := api.GetDataClasses()
	if err != nil {
		afficherErreur(w, err)
		return
	}
	annee := r.URL.Query().Get("annee")
	types := r.URL.Query().Get("type")
	verif := r.URL.Query().Get("verif") == "on"
	liste = services.RechercherFiltre(annee, liste)
	liste = services.RechercherType(types, liste)
	liste = services.RechercherVerif(verif, liste)
	pageTexte := r.URL.Query().Get("page")
	page, err := services.LirePage(pageTexte)
	if err != nil {
		afficherErreur(w, err)
		return
	}
	tailleTexte := r.URL.Query().Get("taille")
	taille, err := services.LireTaille(tailleTexte)
	if err != nil {
		afficherErreur(w, err)
		return
	}
	nbPages := (len(liste) + taille - 1) / taille
	pagePrec := page - 1
	pageSuiv := page + 1
	liste = services.Paginer(page, taille, liste)
	donnees := map[string]any{"Breaches": liste, "Annee": annee, "Type": types, "Verifier": verif, "DataClasses": allTypes, "Page": page, "Taille": taille, "NbPages": nbPages, "PagePrec": pagePrec, "PageSuiv": pageSuiv}
	helpers.Afficher(w, "collection.html", http.StatusOK, donnees)
}

func PageDetail(w http.ResponseWriter, r *http.Request) {
	p, err := api.GetOneBreach(r.PathValue("Name"))
	if err != nil {
		afficherErreur(w, err)
		return
	}
	helpers.Afficher(w, "resource.html", http.StatusOK, p)
}

func afficherErreur(w http.ResponseWriter, err error) {
	log.Println("erreur :", err)
	code := http.StatusServiceUnavailable
	message := "Service momentanément indisponible."
	if errors.Is(err, models.ErrBadRequest) {
		code = http.StatusBadRequest
		message = "Paramètre de fuite invalide."
	} else if errors.Is(err, models.ErrNotFound) {
		code = http.StatusNotFound
		message = "Cette fuite n'existe pas."
	}
	donnees := map[string]any{"Code": code, "Message": message}
	helpers.Afficher(w, "error.html", code, donnees)
}

func PageInconnue(w http.ResponseWriter, r *http.Request) {
	donnees := map[string]any{"Code": http.StatusNotFound, "Message": "Cette page n'existe pas."}
	helpers.Afficher(w, "error.html", http.StatusNotFound, donnees)
}

func PageRecherche(w http.ResponseWriter, r *http.Request) {
	recherche := r.URL.Query().Get("nom")
	liste, err := services.RechercherBreaches(recherche)
	if err != nil {
		afficherErreur(w, err)
		return
	}
	donnees := map[string]any{"Fuites": liste, "Recherche": recherche}
	helpers.Afficher(w, "search.html", http.StatusOK, donnees)
}
