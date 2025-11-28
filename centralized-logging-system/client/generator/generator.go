package generator

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"
)

// LogEntry represents the structure of a log message
type LogEntry struct {
	Message string `json:"message"`
}

// Generator interface for log generation
type Generator interface {
	GenerateLog() (LogEntry, error)
}

// LinuxGenerator generates Linux-style logs
type LinuxGenerator struct {
	Hostname string
}

// WindowsGenerator generates Windows-style logs
type WindowsGenerator struct {
	Hostname string
}

func NewLinuxGenerator(hostname string) *LinuxGenerator {
	return &LinuxGenerator{Hostname: hostname}
}

func NewWindowsGenerator(hostname string) *WindowsGenerator {
	return &WindowsGenerator{Hostname: hostname}
}

func (g *LinuxGenerator) GenerateLog() (LogEntry, error) {
	categories := []string{"syslog", "login", "logout"}
	category := categories[rand.Intn(len(categories))]

	var message string
	timestamp := time.Now().Format(time.RFC3339)

	switch category {
	case "syslog":
		message = fmt.Sprintf("<86> %s sudo: pam_unix(sudo:session): session opened for user root(uid=0) by motadata(uid=1000)", g.Hostname)
	case "login":
		message = fmt.Sprintf("%s %s sshd[1234]: Accepted password for root from 192.168.1.10 port 22 ssh2", timestamp, g.Hostname)
	case "logout":
		message = fmt.Sprintf("%s %s sshd[1234]: Received disconnect from 192.168.1.10 port 22:11: disconnected by user", timestamp, g.Hostname)
	}

	return LogEntry{Message: message}, nil
}

func (g *WindowsGenerator) GenerateLog() (LogEntry, error) {
	categories := []string{"login", "logout", "event", "file", "user"}
	category := categories[rand.Intn(len(categories))]

	var message string
	// Windows logs often don't have a standard timestamp in the message text itself in the same way, 
	// but for simulation we follow the example format.
	
	switch category {
	case "login":
		message = fmt.Sprintf("<134> %s Microsoft-Windows-Security-Auditing: A user account was successfully logged on. Account Name: Motadata", g.Hostname)
	case "logout":
		message = fmt.Sprintf("<134> %s Microsoft-Windows-Security-Auditing: A user account was logged off. Account Name: Motadata", g.Hostname)
	case "event":
		message = fmt.Sprintf("<134> %s Microsoft-Windows-EventLog: Application popup: Windows - System Error : Unknown Hard Error", g.Hostname)
	case "file":
		message = fmt.Sprintf("<134> %s Microsoft-Windows-Security-Auditing: A handle to an object was requested. Object Name: C:\\Secret.txt", g.Hostname)
	case "user":
		message = fmt.Sprintf("<134> %s Microsoft-Windows-Security-Auditing: A user account was created. Account Name: NewUser", g.Hostname)
	}

	return LogEntry{Message: message}, nil
}

func ToJSON(log LogEntry) ([]byte, error) {
	return json.Marshal(log)
}
