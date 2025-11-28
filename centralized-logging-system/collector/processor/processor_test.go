package processor

import (
	"encoding/json"
	"testing"
)

func TestProcess(t *testing.T) {
	// Test Linux Sudo Log
	raw := RawLog{Message: "<86> aiops9242 sudo: pam_unix(sudo:session): session opened for user root(uid=0)"}
	data, _ := json.Marshal(raw)

	enriched, err := Process(data)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if enriched.EventCategory != "linux.sudo" {
		t.Errorf("Expected category linux.sudo, got %s", enriched.EventCategory)
	}
	if enriched.Username != "root" {
		t.Errorf("Expected username root, got %s", enriched.Username)
	}
	if enriched.IsBlacklisted {
		t.Error("Expected not blacklisted")
	}

	// Test Blacklist
	raw = RawLog{Message: "Accepted password for hacker from 1.2.3.4 sshd"}
	data, _ = json.Marshal(raw)
	enriched, err = Process(data)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if enriched.Username != "hacker" {
		t.Errorf("Expected username hacker, got %s", enriched.Username)
	}
	if !enriched.IsBlacklisted {
		t.Error("Expected blacklisted")
	}
	if enriched.Severity != "WARN" {
		t.Errorf("Expected severity WARN, got %s", enriched.Severity)
	}
}
