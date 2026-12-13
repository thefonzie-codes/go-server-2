package main

import (
	"fmt"
	"log"
	"net/http"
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

	// admin
	mux.HandleFunc("POST /admin/reset", config.resetHandler)
	mux.HandleFunc("GET /admin/metrics", config.metricsHandler)

	log.Println("Starting Server on :8080")
	log.Fatal(server.ListenAndServe())
}

func getHealthz(w http.ResponseWriter, req *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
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
	w.Write([]byte(htmlstring))
}
