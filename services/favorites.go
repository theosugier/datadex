package services

import (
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
	return os.WriteFile("data/favorites.json", contenu,0644)
}