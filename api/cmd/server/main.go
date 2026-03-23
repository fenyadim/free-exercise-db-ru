package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/yuhonas/free-exercise-db-ru/api/internal/handlers"
	"github.com/yuhonas/free-exercise-db-ru/api/internal/storage"
)

func main() {
	port := getenv("PORT", "8080")
	exercisesDir := getenv("EXERCISES_DIR", "./exercises_ru")

	log.Printf("Loading exercises from %s ...", exercisesDir)
	store, err := storage.Load(exercisesDir)
	if err != nil {
		log.Fatalf("Failed to load exercises: %v", err)
	}
	log.Printf("Loaded %d exercises", store.Count())

	h := handlers.New(store)
	r := chi.NewRouter()

	// Middleware stack
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))
	r.Use(middleware.Timeout(10 * time.Second))
	r.Use(corsMiddleware)

	// Routes
	r.Get("/health", h.Health)

	r.Get("/exercises", h.ListExercises)
	r.Get("/exercises/{id}", h.GetExercise)

	r.Get("/meta/muscles", h.MetaMuscles)
	r.Get("/meta/levels", h.MetaLevels)
	r.Get("/meta/categories", h.MetaCategories)
	r.Get("/meta/equipment", h.MetaEquipment)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Server listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// corsMiddleware allows all origins, GET only.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
