package forwarder

import (
	"bytes"
	"collector/processor"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Forwarder struct {
	client    *http.Client
	serverURL string
}

func NewForwarder(serverURL string) *Forwarder {
	return &Forwarder{
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
		serverURL: serverURL,
	}
}

func (f *Forwarder) Forward(log *processor.EnrichedLog) error {
	data, err := json.Marshal(log)
	if err != nil {
		return err
	}

	resp, err := f.client.Post(f.serverURL+"/ingest", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("failed to forward log, status: %d", resp.StatusCode)
	}

	return nil
}
