package processor

import (
	"encoding/json"
	"strings"
	"time"
)

// RawLog represents the incoming log structure
type RawLog struct {
	Message string `json:"message"`
}

// EnrichedLog represents the processed log structure
type EnrichedLog struct {
	Timestamp     string `json:"timestamp"`
	EventCategory string `json:"event.category"`
	Username      string `json:"username"`
	Hostname      string `json:"hostname"`
	Severity      string `json:"severity"`
	RawMessage    string `json:"raw.message"`
	IsBlacklisted bool   `json:"is.blacklisted"`
}

var blacklist = map[string]bool{
	"hacker": true,
	"admin":  false, // Example
}

func Process(data []byte) (*EnrichedLog, error) {
	var raw RawLog
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}

	enriched := &EnrichedLog{
		Timestamp:  time.Now().Format(time.RFC3339),
		RawMessage: raw.Message,
		Severity:   "INFO", // Default
	}

	// Simple parsing logic based on examples
	// Linux: <86> aiops9242 sudo: pam_unix(sudo:session): session opened for user root(uid=0) by motadata(uid=1000)
	// Windows: <134> WIN-EQ5V3RA5F7H Microsoft-Windows-Security-Auditing: A user account was successfully logged on. Account Name: Motadata

	msg := raw.Message
	if strings.Contains(msg, "sudo:") {
		enriched.EventCategory = "linux.sudo"
		enriched.Hostname = extractWord(msg, 1) // simplistic
		// Parse "user <username>"
		if idx := strings.Index(msg, "user "); idx != -1 {
			remaining := msg[idx+5:]
			if endIdx := strings.IndexAny(remaining, "( "); endIdx != -1 {
				enriched.Username = remaining[:endIdx]
			} else {
				enriched.Username = remaining
			}
		}
	} else if strings.Contains(msg, "sshd") {
		enriched.EventCategory = "linux.sshd"
		if strings.Contains(msg, "Accepted password for") {
			parts := strings.Split(msg, "Accepted password for ")
			if len(parts) > 1 {
				enriched.Username = strings.Split(parts[1], " ")[0]
			}
		}
	} else if strings.Contains(msg, "Microsoft-Windows-Security-Auditing") {
		enriched.EventCategory = "windows.audit"
		enriched.Hostname = extractWord(msg, 1)
		if strings.Contains(msg, "Account Name:") {
			parts := strings.Split(msg, "Account Name: ")
			if len(parts) > 1 {
				enriched.Username = strings.TrimSpace(parts[1])
			}
		}
	} else {
		enriched.EventCategory = "unknown"
	}

	// Check blacklist
	if enriched.Username != "" && blacklist[enriched.Username] {
		enriched.IsBlacklisted = true
		enriched.Severity = "WARN"
	}

	return enriched, nil
}

func extractWord(s string, index int) string {
	parts := strings.Fields(s)
	if index < len(parts) {
		return parts[index]
	}
	return ""
}
