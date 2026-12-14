package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

var isHealthy atomic.Bool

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

	mux := http.NewServeMux()

	// 1. Endpoint utama untuk ngetes load balancing antar container/pod
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status":    "ok",
			"node":      hostname,
			"timestamp": time.Now().Format(time.RFC3339),
		})
	})

	// 2. Endpoint untuk Liveness / Readiness Probe K8s atau Docker Healthcheck
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if !isHealthy.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintln(w, "unhealthy")
			return
		}
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "healthy")
	})

	// 3. Endpoint untuk bikin healthcheck gagal (simulasi pod not ready / restart probe)
	mux.HandleFunc("POST /unhealthy", func(w http.ResponseWriter, r *http.Request) {
		isHealthy.Store(false)
		log.Printf("[%s] Status diubah menjadi UNHEALTHY", hostname)
		fmt.Fprintln(w, "node set to unhealthy")
	})

	// 4. Endpoint untuk mematikan proses Go secara paksa (simulasi crash / auto-restart)
	mux.HandleFunc("POST /fail", func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] Endpoint /fail dipanggil! Mematikan container...", hostname)
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintln(w, "crashing process now...")

		// Jalankan di goroutine dengan jeda tipis supaya response HTTP sempat terkirim ke client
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
