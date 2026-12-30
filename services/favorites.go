package services

import (
	"datadex/models"
	"encoding/json"
	"os"
)

func LireFavoris() ([]string, error) {

	var favoris []string

	contenu, err := os.ReadFile("data/favorites.json")
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(contenu, &favoris)
	if err != nil {
		return nil, err
	}
	return favoris, nil
}

func EcrireFavoris(favoris []string) error {
	contenu, err := json.Marshal(favoris)
	if err != nil {
		return err
	}
	return os.WriteFile("data/favorites.json", contenu, 0644)
}

func AjouterFavori(nom string) error {
	favoris, err := LireFavoris()
	if err != nil {
		return err
	}
	for _, f := range favoris {
		if f == nom {
			return nil
		}
	}
	favoris = append(favoris, nom)
	return EcrireFavoris(favoris)
}

func RetirerFavori(nom string) error {
	favoris, err := LireFavoris()
	if err != nil {
		return err
	}
	resultat := []string{}
	for _, f := range favoris {
		if f != nom {
			resultat = append(resultat, f)
		}
	}
	return EcrireFavoris(resultat)
}

func FiltrerFavoris(noms []string, liste []models.Breach) []models.Breach {
	var resultat []models.Breach

	for _, p := range liste {
		for _, nom := range noms {
			if p.Name == nom {
				resultat = append(resultat, p)
				break
			}
		}
	}
	return resultat
}
