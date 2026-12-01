package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/ppieniazek/chirpy/internal/database"
)

type apiConfig struct {
	fileServerHits atomic.Int32
	db             *database.Queries
	platform       string
	jwtSecret      string
	polkaKey       string
}

func main() {
	const (
		filepathRoot = "."
		port         = "8080"
	)

	apiCfg, dbConn := cfgSetup()
	defer dbConn.Close()

	rootFileServerHandler := http.StripPrefix("/app", http.FileServer(http.Dir(filepathRoot)))
	mux := http.NewServeMux()
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(rootFileServerHandler))

	mux.HandleFunc("GET /admin/metrics", apiCfg.metricsHandler)
	mux.HandleFunc("POST /admin/reset", apiCfg.resetMetricsHandler)

	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(http.StatusText(http.StatusOK)))
	})

	mux.HandleFunc("GET /api/chirps", apiCfg.listChirpsHandler)
	mux.HandleFunc("GET /api/chirps/{chirpID}", apiCfg.getChirpHandler)
	mux.HandleFunc("POST /api/chirps", apiCfg.createChirpHandler)
	mux.HandleFunc("DELETE /api/chirps/{chirpID}", apiCfg.deleteChirpHandler)

	mux.HandleFunc("POST /api/users", apiCfg.createUserHandler)
	mux.HandleFunc("PUT /api/users", apiCfg.updateUserHandler)
	mux.HandleFunc("POST /api/login", apiCfg.userLoginHandler)
	mux.HandleFunc("POST /api/refresh", apiCfg.refreshHandler)
	mux.HandleFunc("POST /api/revoke", apiCfg.revokeHandler)

	mux.HandleFunc("POST /api/polka/webhooks", apiCfg.polkaWebhooksHandler)

	s := &http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	log.Printf("Serving on port: %s\n", port)
	log.Fatal(s.ListenAndServe())
}

func cfgSetup() (*apiConfig, *sql.DB) {
	godotenv.Load()
	envVars := map[string]string{
		"DB_URL":       "",
		"PLATFORM":     "",
		"TOKEN_SECRET": "",
		"POLKA_KEY":    "",
	}
	for key := range envVars {
		if val, exists := os.LookupEnv(key); exists && val != "" {
			envVars[key] = val
		} else {
			log.Fatalf("%q must be set", key)
		}
	}

	dbConn, err := sql.Open("postgres", envVars["DB_URL"])
	if err != nil {
		log.Fatalf("Couldn't connect to database: %v", err)
	}

	return &apiConfig{
		db:        database.New(dbConn),
		platform:  envVars["PLATFORM"],
		jwtSecret: envVars["TOKEN_SECRET"],
		polkaKey:  envVars["POLKA_KEY"],
	}, dbConn
}
