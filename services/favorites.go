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
