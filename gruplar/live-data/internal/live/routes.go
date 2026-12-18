package live

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/websocket"
)

func Routes(hub *Hub, streamer *Streamer) http.Handler {
	mux := http.NewServeMux()
	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	allowedOrigins := parseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS"))

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return originAllowed(r, allowedOrigins)
		},
	}

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"service": "live-data-service", "status": "UP", "version": "1.0.0",
		})
	})

	mux.HandleFunc("GET /ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Printf("WebSocket acilamadi: %v", err)
			return
		}
		hub.Serve(conn)
	})

	// Govde istege bagli: {"rate": 50}
	mux.HandleFunc("POST /stream/start", requireJWT(jwtSecret, func(w http.ResponseWriter, r *http.Request) {
		body := struct {
			Rate int `json:"rate"`
		}{Rate: DefaultRate}
		err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body)
		if (err != nil && !errors.Is(err, io.EOF)) || body.Rate < 1 || body.Rate > MaxRate {
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": "VALIDATION_ERROR", "message": fmt.Sprintf("rate must be between 1 and %d.", MaxRate),
			})
			return
		}
		streamer.Start(body.Rate)
		writeState(w, streamer)
	}))

	mux.HandleFunc("POST /stream/stop", requireJWT(jwtSecret, func(w http.ResponseWriter, _ *http.Request) {
		streamer.Stop()
		writeState(w, streamer)
	}))

	return mux
}

func writeState(w http.ResponseWriter, streamer *Streamer) {
	running, rate := streamer.State()
	writeJSON(w, http.StatusOK, map[string]any{"streaming": running, "rate": rate})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("JSON yaniti yazilamadi: %v", err)
	}
}
