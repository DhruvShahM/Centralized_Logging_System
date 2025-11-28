package generator

import (
	"strings"
	"testing"
)

func TestLinuxGenerator(t *testing.T) {
	gen := NewLinuxGenerator("test-host")
	log, err := gen.GenerateLog()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if log.Message == "" {
		t.Error("Expected log message, got empty string")
	}
	if !strings.Contains(log.Message, "test-host") {
		t.Errorf("Expected hostname 'test-host' in message, got %s", log.Message)
	}
}

func TestWindowsGenerator(t *testing.T) {
	gen := NewWindowsGenerator("win-host")
	log, err := gen.GenerateLog()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if log.Message == "" {
		t.Error("Expected log message, got empty string")
	}
	if !strings.Contains(log.Message, "win-host") {
		t.Errorf("Expected hostname 'win-host' in message, got %s", log.Message)
	}
}
