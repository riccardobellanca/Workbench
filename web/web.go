// Package web contiene il frontend: template, file statici e contenuti,
// tutti incorporati nell'eseguibile con go:embed.
package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"
)

//go:embed templates static content
var files embed.FS

// Site rende la pagina del portfolio.
type Site struct {
	tmpl    *template.Template
	profile Profile
}

// New legge i contenuti e prepara il template. Fallisce subito all'avvio
// se il JSON o il template contengono errori.
func New() (*Site, error) {
	raw, err := files.ReadFile("content/profile.json")
	if err != nil {
		return nil, err
	}
	var p Profile
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields() // un campo scritto male nel JSON è un errore, non un silenzio
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("content/profile.json: %w", err)
	}

	tmpl, err := template.New("").Funcs(funcs).ParseFS(files, "templates/*.html")
	if err != nil {
		return nil, err
	}
	return &Site{tmpl: tmpl, profile: p}, nil
}

// Index serve la pagina principale.
func (s *Site) Index(w http.ResponseWriter, r *http.Request) {
	// Render in un buffer: se il template fallisce a metà non inviamo HTML troncato.
	var buf bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&buf, "index.html", s.profile); err != nil {
		log.Printf("render index: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}

// Static serve CSS, JS e immagini sotto /static/.
func Static() http.Handler {
	sub, err := fs.Sub(files, "static")
	if err != nil {
		panic(err) // "static" è incorporata a compile time: non può mancare
	}
	return http.StripPrefix("/static/", http.FileServer(http.FS(sub)))
}

var funcs = template.FuncMap{
	// num(0) → "01": numerazione delle righe.
	"num":  func(i int) string { return fmt.Sprintf("%02d", i+1) },
	"year": func() int { return time.Now().Year() },
	// split divide una stringa, es. la tagline sui separatori " | ".
	"split": strings.Split,
}
