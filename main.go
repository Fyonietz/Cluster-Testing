package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

var isHealthy atomic.Bool

func loadSecret(path string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return strings.TrimSpace(string(data)), true
}

func main() {
	isHealthy.Store(true)

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown-node"
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	secretPath := os.Getenv("SECRET_PATH")
	if secretPath == "" {
		secretPath = "/run/secrets/sim_db_pass"
	}

	mux := http.NewServeMux()

	// 1. Endpoint utama untuk ngetes load balancing antar container/pod
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		_, secretLoaded := loadSecret(secretPath)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status":        "ok",
			"node":          hostname,
			"secret_loaded": secretLoaded,
			"timestamp":     time.Now().Format(time.RFC3339),
		})
	})

	// 2. Endpoint untuk simulasi & verifikasi pembacaan Docker/K8s Secret
	mux.HandleFunc("GET /secret", func(w http.ResponseWriter, r *http.Request) {
		val, ok := loadSecret(secretPath)
		w.Header().Set("Content-Type", "application/json")
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]any{
				"node":   hostname,
				"loaded": false,
				"path":   secretPath,
				"error":  "secret file not found",
			})
			return
		}

		// Masking sebagian karakter + tampilkan nilai penuh untuk keperluan PoC
		masked := "***"
		if len(val) > 4 {
			masked = val[:2] + strings.Repeat("*", len(val)-4) + val[len(val)-2:]
		}

		json.NewEncoder(w).Encode(map[string]any{
			"node":         hostname,
			"loaded":       true,
			"path":         secretPath,
			"masked_value": masked,
			"raw_value":    val, // Khusus lab/PoC untuk membuktikan isi secret terbaca
		})
	})

	// 3. Endpoint untuk Liveness / Readiness Probe K8s atau Docker Healthcheck
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if !isHealthy.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintln(w, "unhealthy")
			return
		}
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "healthy")
	})

	// 4. Endpoint untuk bikin healthcheck gagal (simulasi pod not ready / restart probe)
	mux.HandleFunc("POST /unhealthy", func(w http.ResponseWriter, r *http.Request) {
		isHealthy.Store(false)
		log.Printf("[%s] Status diubah menjadi UNHEALTHY", hostname)
		fmt.Fprintln(w, "node set to unhealthy")
	})

	// 5. Endpoint untuk mematikan proses Go secara paksa (simulasi crash / auto-restart)
	mux.HandleFunc("POST /fail", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] Endpoint /fail dipanggil! Mematikan container...", hostname)
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "crashing process now...")

		go func() {
			time.Sleep(100 * time.Millisecond)
			os.Exit(1)
		}()
	})

	log.Printf("Server jalan di port %s pada node/pod: %s\n", port, hostname)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
}
