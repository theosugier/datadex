package services

import (
	"strings"

	"datadex/api"
	"datadex/models"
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
