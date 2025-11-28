package main

import (
	"client/generator"
	"client/sender"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

var (
	logsSent      uint64
	logsGenerated uint64
)

func main() {
	targetAddr := flag.String("target", "localhost:9000", "Target address (host:port)")
	protocol := flag.String("protocol", "tcp", "Protocol (tcp/udp)")
	clientType := flag.String("type", "linux", "Client type (linux/windows)")
	hostname := flag.String("hostname", "client-1", "Hostname")
	flag.Parse()

	// Metrics endpoint
	go func() {
		http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, "logs_generated: %d\nlogs_sent: %d\n", atomic.LoadUint64(&logsGenerated), atomic.LoadUint64(&logsSent))
		})
		log.Println("Metrics server listening on :8080")
		http.ListenAndServe(":8080", nil)
	}()

	var gen generator.Generator
	if *clientType == "windows" {
		gen = generator.NewWindowsGenerator(*hostname)
	} else {
		gen = generator.NewLinuxGenerator(*hostname)
	}

	var snd sender.Sender
	var err error

	// Retry connection logic
	for {
		if *protocol == "udp" {
			snd, err = sender.NewUDPSender(*targetAddr)
		} else {
			snd, err = sender.NewTCPSender(*targetAddr)
		}
		if err == nil {
			break
		}
		log.Printf("Failed to connect to %s: %v. Retrying in 2 seconds...", *targetAddr, err)
		time.Sleep(2 * time.Second)
	}
	defer snd.Close()

	log.Printf("Connected to %s via %s", *targetAddr, *protocol)

	ticker := time.NewTicker(time.Duration(1000+time.Now().UnixNano()%1000) * time.Millisecond) // Random 1-2s
	defer ticker.Stop()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		for {
			select {
			case <-ticker.C:
				entry, err := gen.GenerateLog()
				if err != nil {
					log.Printf("Error generating log: %v", err)
					continue
				}
				atomic.AddUint64(&logsGenerated, 1)

				data, err := generator.ToJSON(entry)
				if err != nil {
					log.Printf("Error marshaling log: %v", err)
					continue
				}

				if err := snd.Send(data); err != nil {
					log.Printf("Error sending log: %v", err)
					// Try to reconnect? For now just log error.
				} else {
					atomic.AddUint64(&logsSent, 1)
					fmt.Printf("Sent log: %s\n", string(data))
				}
			case <-quit:
				log.Println("Shutting down log generator...")
				return
			}
		}
	}()

	wg.Wait()
	log.Println("Client stopped.")
}
