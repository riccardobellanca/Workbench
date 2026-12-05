package main

import (
	"cmp"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/riccardobellanca/Workbench/internal/handler"
	"github.com/riccardobellanca/Workbench/web"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// API
	r.Route("/api", func(r chi.Router) {
		r.Get("/hello", handler.Hello)
	})

	// Frontend: pagina del portfolio + CSS/JS sotto /static/
	site, err := web.New()
	if err != nil {
		log.Fatalf("frontend: %v", err)
	}
	r.Get("/", site.Index)
	r.Handle("/static/*", web.Static())

	// La porta si cambia con la variabile d'ambiente PORT (es. PORT=9000 make run).
	port := cmp.Or(os.Getenv("PORT"), "8080")
	log.Printf("Server in ascolto su http://localhost:%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
