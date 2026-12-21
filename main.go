package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func main() {
	mux := http.NewServeMux()

	server := http.Server{
		Handler: mux,
		Addr:    ":8080",
	}

	var config apiConfig
	config.fileserverHits.Store(0)

	// app
	mux.Handle("GET /app/", config.middlewareMetricsInc(http.StripPrefix("/app/", http.FileServer(http.Dir(".")))))

	// api
	mux.HandleFunc("GET /api/healthz", getHealthz)
	mux.HandleFunc("POST /api/validate_chirp", config.validateChirpHandler)

	// admin
	mux.HandleFunc("POST /admin/reset", config.resetHandler)
	mux.HandleFunc("GET /admin/metrics", config.metricsHandler)

	log.Println("Starting Server on :8080")
	log.Fatal(server.ListenAndServe())
}

func getHealthz(w http.ResponseWriter, req *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("OK"))
	if err != nil {
		w.WriteHeader(500)
		log.Printf("Error in writing to ResponseWriter: %s", err)
	}
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) resetHandler(w http.ResponseWriter, _ *http.Request) {
	log.Println("Resetting count...")
	log.Printf("Hits now at: %d", cfg.fileserverHits.Load())
	cfg.fileserverHits.Store(0)
	w.WriteHeader(http.StatusOK)
}

func (cfg *apiConfig) metricsHandler(w http.ResponseWriter, req *http.Request) {
	htmlstring := fmt.Sprintf(`<html>
		<body>
		<h1>Welcome, Chirpy Admin</h1>
		<p>Chirpy has been visited %d times!</p>
		</body>
		</html>`, cfg.fileserverHits.Load())

	w.Header().Add("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(htmlstring))
	if err != nil {
		w.WriteHeader(500)
		log.Printf("Error in writing to ResponseWriter: %s", err)
	}
}

func (cfg *apiConfig) validateChirpHandler(w http.ResponseWriter, req *http.Request) {
	type chirp struct {
		Body string `json:"body"`
	}

	decoder := json.NewDecoder(req.Body)
	chirpBody := chirp{}
	err := decoder.Decode(&chirpBody)
	if err != nil {
		log.Printf("Error decoding chirp body: %s", err)
		w.WriteHeader(500)
		return
	}
	log.Printf("chirpBody: %#v", chirpBody.Body)
	log.Printf("chirpBody: %#v", len(chirpBody.Body))

	if len(chirpBody.Body) > 140 {
		log.Print("Chirps cannot be longer than 140 chars.")
		w.WriteHeader(400)
		_, err := w.Write([]byte("Your chirp too long bruh"))
		if err != nil {
			w.WriteHeader(500)
			log.Printf("Error in writing to ResponseWriter: %s", err)
		}
		return
	}

	filteredChirp := filterProfanity(chirpBody.Body)

	type returnChirp struct {
		Valid       bool   `json:"valid"`
		CleanedBody string `json:"cleaned_body"`
	}

	respBody := returnChirp{
		Valid:       true,
		CleanedBody: filteredChirp,
	}

	resp, err := json.Marshal(respBody)
	if err != nil {
		log.Printf("Error marshalling JSON: %s", err)
		w.WriteHeader(500)
		return
	}

	log.Printf("response: %#v", respBody)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, err = w.Write(resp)
	if err != nil {
		w.WriteHeader(500)
		log.Printf("Error in writing to ResponseWriter: %s", err)
	}
}

func filterProfanity(chirp string) (cleanChirp string) {
	// let me have fun ok
	nonoWords := []string{"kerfuffle", "sharbert", "fornax"}
	final := strings.Split(chirp, " ")
	splitString := strings.Split(strings.ToLower(chirp), " ")

	for _, nono := range nonoWords {
		for i, word := range splitString {
			if nono == word {
				final[i] = "****"
			}
		}
	}

	return strings.Join(final, " ")
}

// func respondWithError(w http.ResponseWriter, code int, msg string) {
// 	http.Error(w, msg, code)
// }
// func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {}
