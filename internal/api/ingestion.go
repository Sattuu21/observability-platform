package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/observability-platform/metrics/internal/storage"
)

// IngestionAPI handles metric ingestion
type IngestionAPI struct {
	storage *storage.MemoryStorage
}

// MetricPayload represents an incoming metric
type MetricPayload struct {
	Name      string            `json:"name"`
	Labels    map[string]string `json:"labels"`
	Value     float64           `json:"value"`
	Timestamp *int64            `json:"timestamp,omitempty"` // Optional, defaults to now
}

// BatchMetricPayload represents a batch of metrics
type BatchMetricPayload struct {
	Metrics []MetricPayload `json:"metrics"`
}

// NewIngestionAPI creates a new ingestion API
func NewIngestionAPI(storage *storage.MemoryStorage) *IngestionAPI {
	return &IngestionAPI{
		storage: storage,
	}
}

// HandlePush handles single metric push
func (api *IngestionAPI) HandlePush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var payload MetricPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, fmt.Sprintf("Invalid JSON: %v", err), http.StatusBadRequest)
		return
	}

	// Validate payload
	if payload.Name == "" {
		http.Error(w, "Metric name is required", http.StatusBadRequest)
		return
	}

	// Use current time if timestamp not provided
	timestamp := time.Now().UnixMilli()
	if payload.Timestamp != nil {
		timestamp = *payload.Timestamp
	}

	// Initialize labels map if nil
	if payload.Labels == nil {
		payload.Labels = make(map[string]string)
	}

	// Insert metric
	if err := api.storage.Insert(payload.Name, payload.Labels, timestamp, payload.Value); err != nil {
		http.Error(w, fmt.Sprintf("Failed to insert metric: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "success",
	})
}

// HandleBatchPush handles batch metric push
func (api *IngestionAPI) HandleBatchPush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var payload BatchMetricPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, fmt.Sprintf("Invalid JSON: %v", err), http.StatusBadRequest)
		return
	}

	// Insert all metrics
	inserted := 0
	for _, metric := range payload.Metrics {
		if metric.Name == "" {
			continue
		}

		timestamp := time.Now().UnixMilli()
		if metric.Timestamp != nil {
			timestamp = *metric.Timestamp
		}

		if metric.Labels == nil {
			metric.Labels = make(map[string]string)
		}

		if err := api.storage.Insert(metric.Name, metric.Labels, timestamp, metric.Value); err != nil {
			fmt.Printf("Failed to insert metric %s: %v\n", metric.Name, err)
			continue
		}
		inserted++
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "success",
		"inserted": inserted,
		"total":    len(payload.Metrics),
	})
}

// HandleStats returns storage statistics
func (api *IngestionAPI) HandleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := api.storage.Stats()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
