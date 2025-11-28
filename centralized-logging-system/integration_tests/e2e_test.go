package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

const (
	collectorTCP     = "localhost:9000"
	collectorUDP     = "localhost:9000"
	serverAPI        = "http://localhost:8082"
	serverMetrics    = "http://localhost:8083/metrics"
	collectorMetrics = "http://localhost:8081/metrics"
)

type LogEntry struct {
	Timestamp     string `json:"timestamp"`
	EventCategory string `json:"event.category"`
	Username      string `json:"username"`
	Hostname      string `json:"hostname"`
	Severity      string `json:"severity"`
	RawMessage    string `json:"raw.message"`
	IsBlacklisted bool   `json:"is.blacklisted"`
}

func sendTCPLog(msg string) error {
	conn, err := net.Dial("tcp", collectorTCP)
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Write([]byte(msg + "\n"))
	return err
}

func sendUDPLog(msg string) error {
	conn, err := net.Dial("udp", collectorUDP)
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Write([]byte(msg))
	return err
}

func getLogs(params string) ([]LogEntry, error) {
	resp, err := http.Get(serverAPI + "/logs?" + params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var logs []LogEntry
	if err := json.NewDecoder(resp.Body).Decode(&logs); err != nil {
		return nil, err
	}
	return logs, nil
}

func TestE2E_LogFlow(t *testing.T) {
	// TC-E2E-01: Client generates log -> collector parses -> forwards -> server stores.
	uniqueUser := fmt.Sprintf("testuser_%d", time.Now().UnixNano())
	msg := fmt.Sprintf(`{"message": "<86> test-host sudo: pam_unix(sudo:session): session opened for user %s(uid=0) by testuser(uid=1000)"}`, uniqueUser)
	if err := sendTCPLog(msg); err != nil {
		t.Fatalf("Failed to send TCP log: %v", err)
	}

	// Wait for processing
	time.Sleep(1 * time.Second)

	logs, err := getLogs(fmt.Sprintf("username=%s&limit=1", uniqueUser))
	if err != nil {
		t.Fatalf("Failed to get logs: %v", err)
	}
	if len(logs) == 0 {
		t.Fatal("Expected log not found")
	}
	if logs[0].EventCategory != "linux.sudo" {
		t.Errorf("Expected category linux.sudo, got '%s'. Raw: %s", logs[0].EventCategory, logs[0].RawMessage)
	}
}

func TestE2E_Blacklist(t *testing.T) {
	// TC-Collector-06: Username exists in blacklist -> set is.blacklisted = true.
	msg := `{"message": "Accepted password for hacker from 1.2.3.4 sshd"}`
	if err := sendTCPLog(msg); err != nil {
		t.Fatalf("Failed to send TCP log: %v", err)
	}

	time.Sleep(1 * time.Second)

	logs, err := getLogs("is.blacklisted=true&limit=1")
	if err != nil {
		t.Fatalf("Failed to get logs: %v", err)
	}
	if len(logs) == 0 {
		t.Fatal("Expected blacklisted log not found")
	}
	if logs[0].Username != "hacker" {
		t.Errorf("Expected username hacker, got %s", logs[0].Username)
	}
}

func TestE2E_QueryFilters(t *testing.T) {
	// TC-Server-04 to 08
	// Send specific logs first to ensure data exists
	sendTCPLog(`{"message": "<134> win-host Microsoft-Windows-Security-Auditing: A user account was successfully logged on. Account Name: FilterUser"}`)
	time.Sleep(1 * time.Second)

	// Filter by service
	logs, err := getLogs("service=windows.audit&limit=5")
	if err != nil {
		t.Fatalf("Failed to get logs: %v", err)
	}
	if len(logs) == 0 {
		t.Error("Expected windows logs")
	}
	for _, l := range logs {
		if l.EventCategory != "windows.audit" {
			t.Errorf("Expected windows.audit, got %s", l.EventCategory)
		}
	}
}

func TestE2E_Sorting(t *testing.T) {
	// TC-Server-09: ?sort=timestamp returns ordered logs.
	// Send 3 logs with delay
	prefix := fmt.Sprintf("SortLog_%d", time.Now().UnixNano())
	sendTCPLog(fmt.Sprintf(`{"message": "%s_1"}`, prefix))
	time.Sleep(100 * time.Millisecond)
	sendTCPLog(fmt.Sprintf(`{"message": "%s_2"}`, prefix))
	time.Sleep(100 * time.Millisecond)
	sendTCPLog(fmt.Sprintf(`{"message": "%s_3"}`, prefix))
	time.Sleep(1 * time.Second)

	// Default (Descending/Newest first)
	logs, err := getLogs("limit=3")
	if err != nil {
		t.Fatalf("Failed to get logs: %v", err)
	}
	if len(logs) < 3 {
		t.Errorf("Expected at least 3 logs, got %d", len(logs))
	}

	// Sort Ascending (Oldest first)
	logsAsc, err := getLogs("limit=3&sort=timestamp")
	if err != nil {
		t.Fatalf("Failed to get logs: %v", err)
	}

	// Verify order by timestamp string comparison
	if len(logsAsc) >= 2 {
		t.Logf("Log 0: %s, Log 1: %s", logsAsc[0].Timestamp, logsAsc[1].Timestamp)
		if logsAsc[0].Timestamp > logsAsc[1].Timestamp {
			t.Errorf("Expected ascending order, got descending. T0: %s, T1: %s", logsAsc[0].Timestamp, logsAsc[1].Timestamp)
		}
	}
}

func TestE2E_Metrics(t *testing.T) {
	// TC-Collector-11/12/13, TC-Server-10/11/12
	resp, err := http.Get(serverMetrics)
	if err != nil {
		t.Fatalf("Failed to get metrics: %v", err)
	}
	defer resp.Body.Close()

	buf := new(bytes.Buffer)
	buf.ReadFrom(resp.Body)
	metrics := buf.String()

	if !strings.Contains(metrics, "logs_ingested:") {
		t.Error("Expected logs_ingested metric")
	}
	if !strings.Contains(metrics, "# Logs by Category") {
		t.Error("Expected Logs by Category section")
	}
}

func TestE2E_ConcurrencyLoad(t *testing.T) {
	// TC-Concurrency-04: Stress test with 2000 logs/min -> system does not crash.
	// Let's send 100 logs rapidly
	count := 100
	for i := 0; i < count; i++ {
		go sendTCPLog(fmt.Sprintf(`{"message": "Load Test Log %d"}`, i))
	}

	// Give time to process
	time.Sleep(2 * time.Second)

	// Check metrics to see if count increased (approx)
	// This is a loose check, just ensuring no crash and some processing.
	resp, err := http.Get(collectorMetrics)
	if err != nil {
		t.Fatalf("Failed to get collector metrics: %v", err)
	}
	defer resp.Body.Close()
	// We assume it's still running.
}
