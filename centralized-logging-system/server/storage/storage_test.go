package storage

import (
	"os"
	"testing"
)

func TestFileStorage(t *testing.T) {
	tmpFile := "test_logs.json"
	defer os.Remove(tmpFile)

	store := NewFileStorage(tmpFile)

	entry := LogEntry{
		EventCategory: "test.cat",
		Severity:      "INFO",
		Username:      "user1",
	}

	if err := store.Save(entry); err != nil {
		t.Fatalf("Failed to save log: %v", err)
	}

	// Test Query
	filters := map[string]string{"username": "user1"}
	logs, err := store.Query(filters, 10, "")
	if err != nil {
		t.Fatalf("Failed to query logs: %v", err)
	}
	if len(logs) != 1 {
		t.Errorf("Expected 1 log, got %d", len(logs))
	}
	if logs[0].Username != "user1" {
		t.Errorf("Expected username user1, got %s", logs[0].Username)
	}

	// Test Filter mismatch
	filters = map[string]string{"username": "user2"}
	logs, err = store.Query(filters, 10, "")
	if err != nil {
		t.Fatalf("Failed to query logs: %v", err)
	}
	if len(logs) != 0 {
		t.Errorf("Expected 0 logs, got %d", len(logs))
	}
}
