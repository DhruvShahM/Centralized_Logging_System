package main

import (
	"collector/forwarder"
	"collector/processor"
	"collector/receiver"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
)

var (
	logsReceived  uint64
	logsProcessed uint64
	logsForwarded uint64

	metricsMu      sync.Mutex
	logsByCategory = make(map[string]uint64)
	logsBySeverity = make(map[string]uint64)
)

func updateMetrics(enriched *processor.EnrichedLog) {
	metricsMu.Lock()
	defer metricsMu.Unlock()
	logsByCategory[enriched.EventCategory]++
	logsBySeverity[enriched.Severity]++
}

func main() {
	port := flag.String("port", "9000", "Port to listen on")
	protocol := flag.String("protocol", "tcp", "Protocol (tcp/udp)")
	serverURL := flag.String("server", "http://localhost:8082", "Central Logging Server URL")
	workers := flag.Int("workers", 5, "Number of worker routines")
	flag.Parse()

	// Metrics endpoint
	go func() {
		http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
			metricsMu.Lock()
			defer metricsMu.Unlock()

			fmt.Fprintf(w, "logs_received: %d\nlogs_processed: %d\nlogs_forwarded: %d\n",
				atomic.LoadUint64(&logsReceived), atomic.LoadUint64(&logsProcessed), atomic.LoadUint64(&logsForwarded))

			fmt.Fprintln(w, "\n# Logs by Category")
			for k, v := range logsByCategory {
				fmt.Fprintf(w, "%s: %d\n", k, v)
			}

			fmt.Fprintln(w, "\n# Logs by Severity")
			for k, v := range logsBySeverity {
				fmt.Fprintf(w, "%s: %d\n", k, v)
			}
		})
		log.Println("Metrics server listening on :8081")
		http.ListenAndServe(":8081", nil)
	}()

	logChan := make(chan []byte, 1000) // Buffered channel
	var r receiver.Receiver

	if *protocol == "udp" {
		r = receiver.NewUDPReceiver(*port)
	} else {
		r = receiver.NewTCPReceiver(*port)
	}

	if err := r.Start(logChan); err != nil {
		log.Fatalf("Failed to start receiver: %v", err)
	}
	defer r.Close()

	fwd := forwarder.NewForwarder(*serverURL)

	var wg sync.WaitGroup
	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			log.Printf("Worker %d started", id)
			for data := range logChan {
				atomic.AddUint64(&logsReceived, 1)

				enriched, err := processor.Process(data)
				if err != nil {
					log.Printf("Worker %d: Error processing log: %v", id, err)
					continue
				}
				atomic.AddUint64(&logsProcessed, 1)
				updateMetrics(enriched)

				if err := fwd.Forward(enriched); err != nil {
					log.Printf("Worker %d: Error forwarding log: %v", id, err)
				} else {
					atomic.AddUint64(&logsForwarded, 1)
				}
			}
			log.Printf("Worker %d stopped", id)
		}(i)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down collector...")
	close(logChan) // Close channel to stop workers
	wg.Wait()
	log.Println("Collector stopped.")
}
