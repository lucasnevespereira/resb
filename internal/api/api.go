package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/lucasnevespereira/resb/internal/models"
	"github.com/lucasnevespereira/resb/internal/render"
)

const (
	maxBodyBytes = 5 << 20 // room for a resume with an embedded photo
	// Each print starts its own Chrome, so a few at a time is all a small host takes.
	maxConcurrentPrints = 4
)

func Handler(renderer *render.Renderer) http.Handler {
	slots := make(chan struct{}, maxConcurrentPrints)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "OK"})
	})

	mux.HandleFunc("POST /pdf", func(w http.ResponseWriter, r *http.Request) {
		var resume models.Resume
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&resume); err != nil {
			status := http.StatusBadRequest
			if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
				status = http.StatusRequestEntityTooLarge
			}
			writeError(w, status, "invalid resume JSON: "+err.Error())
			return
		}

		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		case <-r.Context().Done():
			return
		}

		pdf, err := renderer.PDF(r.Context(), resume)
		if err != nil {
			if errors.Is(err, render.ErrUnknownTemplate) {
				writeError(w, http.StatusBadRequest, err.Error())
				return
			}
			log.Printf("error: %v", err)
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Write(pdf)
	})

	return mux
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]any{"error": msg, "status": status})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
