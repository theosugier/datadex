package api

import (
	"datadex/models"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const baseURL = "https://haveibeenpwned.com/api/v3"

var client = &http.Client{
	Timeout: 5 * time.Second,
}

func fetch(url string, cible any) error {
	// je prépare la requête
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "DataDex/1.0 (github.com/theosugier)")

	// j'appuie sur Send
	resp, err := client.Do(req)
	if err != nil {
		return models.ErrUnavailable
	}
	defer resp.Body.Close() // je referme la réponse à la fin

	// je regarde le code avant d'ouvrir
	if resp.StatusCode == http.StatusNotFound {
		return models.ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return models.ErrUnavailable
	}

	// je range le JSON dans la boîte
	return json.NewDecoder(resp.Body).Decode(cible)
}

func GetAllBreach() ([]models.Breach, error) {
	var liste []models.Breach
	err := fetch(baseURL+"/breaches", &liste)
	return liste, err
}

func GetDataClasses() ([]string, error) {
	var liste []string
	err := fetch(baseURL+"/dataclasses", &liste)
	return liste, err
}

func GetOneBreach(Name string) (models.Breach, error) {
	var p models.Breach
	err := fetch(fmt.Sprintf("%s/breach/%s", baseURL, Name), &p)
	if err != nil {
		return p, err
	}
	return p, nil
}
