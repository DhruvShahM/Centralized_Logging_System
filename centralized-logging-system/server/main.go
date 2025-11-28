package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"server/storage"
	"strconv"
	"sync"
	"sync/atomic"
)

var (
	logsIngested uint64

	metricsMu      sync.Mutex
	logsByCategory = make(map[string]uint64)
	logsBySeverity = make(map[string]uint64)
)

func updateMetrics(entry storage.LogEntry) {
	metricsMu.Lock()
	defer metricsMu.Unlock()
	logsByCategory[entry.EventCategory]++
	logsBySeverity[entry.Severity]++
}

func main() {
	port := flag.String("port", "8082", "Port to listen on")
	storagePath := flag.String("storage", "logs.json", "Path to log storage file")
	flag.Parse()

	store := storage.NewFileStorage(*storagePath)

	// Metrics endpoint
	go func() {
		http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
			metricsMu.Lock()
			defer metricsMu.Unlock()

			fmt.Fprintf(w, "logs_ingested: %d\n", atomic.LoadUint64(&logsIngested))

			fmt.Fprintln(w, "\n# Logs by Category")
			for k, v := range logsByCategory {
				fmt.Fprintf(w, "%s: %d\n", k, v)
			}

			fmt.Fprintln(w, "\n# Logs by Severity")
			for k, v := range logsBySeverity {
				fmt.Fprintf(w, "%s: %d\n", k, v)
			}
		})
		log.Println("Metrics server listening on :8083")
		http.ListenAndServe(":8083", nil)
	}()

	http.HandleFunc("/ingest", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var entry storage.LogEntry
		if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		if err := store.Save(entry); err != nil {
			log.Printf("Error saving log: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		atomic.AddUint64(&logsIngested, 1)
		updateMetrics(entry)
		w.WriteHeader(http.StatusOK)
	})

	http.HandleFunc("/logs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		query := r.URL.Query()
		filters := make(map[string]string)
		if v := query.Get("service"); v != "" {
			filters["service"] = v
		}
		if v := query.Get("level"); v != "" {
			filters["level"] = v
		}
		if v := query.Get("username"); v != "" {
			filters["username"] = v
		}
		if v := query.Get("is.blacklisted"); v != "" {
			filters["is.blacklisted"] = v
		}

		limit := 10 // Default
		if v := query.Get("limit"); v != "" {
			if l, err := strconv.Atoi(v); err == nil {
				limit = l
			}
		}

		sortField := query.Get("sort")

		logs, err := store.Query(filters, limit, sortField)
		if err != nil {
			log.Printf("Error querying logs: %v", err)
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(logs)
	})

	log.Printf("Log Server listening on :%s", *port)
	log.Fatal(http.ListenAndServe(":"+*port, nil))
}
