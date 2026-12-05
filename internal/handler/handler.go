// Package handler contiene gli handler HTTP dell'applicazione.
package handler

import (
	"encoding/json"
	"net/http"
)

// Hello risponde con un saluto in JSON.
func Hello(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"message": "Hello, World!"})
}

// writeJSON serializza v come JSON e lo scrive nella risposta con lo status indicato.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
