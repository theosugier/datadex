package routes

import (
	"net/http"

	"datadex/controllers"
)

func Routeur() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /breaches", controllers.PageCollection)
	mux.HandleFunc("GET /breaches/{Name}", controllers.PageDetail)
	mux.HandleFunc("GET /{$}", controllers.PageAccueil)
	mux.HandleFunc("GET /about", controllers.PageAPropos)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("assets"))))
	mux.HandleFunc("GET /search", controllers.PageRecherche)
	mux.HandleFunc("/", controllers.PageInconnue)
	return mux
}
