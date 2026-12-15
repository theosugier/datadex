package services

import (
	"datadex/api"
	"datadex/models"
	"strconv"
	"strings"
)

func RechercherBreaches(nom string) ([]models.Breach, error) {
	liste, err := api.GetAllBreach()
	if err != nil {
		return nil, err
	}
	nom = strings.ToLower(strings.TrimSpace(nom))
	if nom == "" {
		return liste, nil
	}
	var trouves []models.Breach
	for _, p := range liste {
		if strings.Contains(strings.ToLower(p.Title), nom) || strings.Contains(strings.ToLower(p.Domain), nom) {
			trouves = append(trouves, p)
		}
	}
	return trouves, nil
}

func RechercherFiltre(nom string, liste []models.Breach) []models.Breach {
	nom = strings.TrimSpace(nom)
	if nom == "" {
		return liste
	}
	var trouves []models.Breach
	for _, p := range liste {
		if strings.HasPrefix(p.BreachDate, nom) {
			trouves = append(trouves, p)
		}
	}
	return trouves
}

func RechercherType(nom string, liste []models.Breach) []models.Breach {
	nom = strings.TrimSpace(nom)
	if nom == "" {
		return liste
	}
	var trouves []models.Breach
	for _, p := range liste {
		for _, donnee := range p.DataClasses {
			if nom == donnee {
				trouves = append(trouves, p)
				break
			}
		}
	}
	return trouves
}

func RechercherVerif(verif bool, liste []models.Breach) []models.Breach {
	if !verif {
		return liste
	}
	var trouves []models.Breach
	for _, p := range liste {
		if p.IsVerified {
			trouves = append(trouves, p)
		}
	}
	return trouves
}

func Paginer(page int, taille int, liste []models.Breach) []models.Breach {
	debut := (page - 1) * taille
	fin := debut + taille
	if debut >= len(liste) {
		return nil
	}
	if fin > len(liste) {
		fin = len(liste)
	}
	return liste[debut:fin]
}

func LirePage(texte string) (int, error) {
	if texte == "" {
		return 1, nil
	}
	page, err := strconv.Atoi(texte)
	if err != nil || page <= 0 {
		return 0, models.ErrBadRequest
	}
	return page, nil
}

func LireTaille(texte string) (int, error) {
	if texte == "" {
		return 20, nil
	}
	taille, err := strconv.Atoi(texte)
	if err != nil || taille != 10 && taille != 20 && taille != 30 {
		return 0, models.ErrBadRequest
	}
	return taille, nil
}
