package storage

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
	"sync"
)

// LogEntry mirrors the enriched log structure
type LogEntry struct {
	Timestamp     string `json:"timestamp"`
	EventCategory string `json:"event.category"`
	Username      string `json:"username"`
	Hostname      string `json:"hostname"`
	Severity      string `json:"severity"`
	RawMessage    string `json:"raw.message"`
	IsBlacklisted bool   `json:"is.blacklisted"`
}

type Storage interface {
	Save(log LogEntry) error
	Query(filters map[string]string, limit int, sortField string) ([]LogEntry, error)
}

type FileStorage struct {
	filePath string
	mu       sync.Mutex
}

func NewFileStorage(filePath string) *FileStorage {
	return &FileStorage{filePath: filePath}
}

func (s *FileStorage) Save(log LogEntry) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.OpenFile(s.filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	data, err := json.Marshal(log)
	if err != nil {
		return err
	}

	if _, err := f.Write(append(data, '\n')); err != nil {
		return err
	}
	return nil
}

func (s *FileStorage) Query(filters map[string]string, limit int, sortField string) ([]LogEntry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.Open(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []LogEntry{}, nil
		}
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	var allLogs []LogEntry
	for scanner.Scan() {
		var log LogEntry
		if err := json.Unmarshal(scanner.Bytes(), &log); err != nil {
			continue
		}
		allLogs = append(allLogs, log)
	}

	// Filter first
	var filtered []LogEntry
	for _, log := range allLogs {
		match := true
		for k, v := range filters {
			switch k {
			case "service":
				if !strings.Contains(log.EventCategory, v) {
					match = false
				}
			case "level":
				if !strings.EqualFold(log.Severity, v) {
					match = false
				}
			case "username":
				if log.Username != v {
					match = false
				}
			case "is.blacklisted":
				if v == "true" && !log.IsBlacklisted {
					match = false
				} else if v == "false" && log.IsBlacklisted {
					match = false
				}
			}
			if !match {
				break
			}
		}
		if match {
			filtered = append(filtered, log)
		}
	}

	// Sort (simple bubble sort or similar for assignment, or just reverse if timestamp)
	// Default is oldest first (append order). If sort=timestamp, we might want newest first?
	// The requirement says "?sort=timestamp". Usually implies ascending.
	// But logs are usually viewed descending.
	// Let's assume if sort=timestamp, we keep it as is (ascending).
	// If sort=-timestamp (descending), we reverse.
	// For simplicity, let's just reverse if sortField is "timestamp_desc" or default to newest first if not specified?
	// The prompt example is "?sort=timestamp".
	// Let's implement a simple reverse if requested, otherwise return as is (ascending).
	// Actually, previous implementation returned newest first (iterated backwards).
	// Let's stick to newest first by default, and allow oldest first if requested?
	// Or just implement what was asked.

	// Re-implementing to be explicit:
	// 1. Filter
	// 2. Sort (if needed)
	// 3. Limit

	// Default: Newest first (reverse order of file)
	if sortField == "timestamp" {
		// Ascending (Oldest first) - already in that order
	} else {
		// Default: Descending (Newest first)
		for i, j := 0, len(filtered)-1; i < j; i, j = i+1, j-1 {
			filtered[i], filtered[j] = filtered[j], filtered[i]
		}
	}

	if limit > 0 && len(filtered) > limit {
		filtered = filtered[:limit]
	}

	return filtered, nil
}
