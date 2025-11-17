package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/observability-platform/metrics/internal/query"
	"github.com/observability-platform/metrics/internal/storage"
)

// QueryAPI handles query requests
type QueryAPI struct {
	storage *storage.MemoryStorage
	engine  *query.Engine
}

// QueryResponse represents a query response
type QueryResponse struct {
	Status string                 `json:"status"`
	Data   []storage.QueryResult  `json:"data,omitempty"`
	Error  string                 `json:"error,omitempty"`
}

// NewQueryAPI creates a new query API
func NewQueryAPI(storage *storage.MemoryStorage) *QueryAPI {
	return &QueryAPI{
		storage: storage,
		engine:  query.NewEngine(storage),
	}
}

// HandleQuery handles query requests
func (api *QueryAPI) HandleQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse query parameters
	q := r.URL.Query()

	// Get metric name
	metricName := q.Get("metric")

	// Get time range
	var start, end int64
	startStr := q.Get("start")
	endStr := q.Get("end")

	if startStr != "" {
		val, err := strconv.ParseInt(startStr, 10, 64)
		if err != nil {
			http.Error(w, "Invalid start timestamp", http.StatusBadRequest)
			return
		}
		start = val
	} else {
		// Default: last hour
		start = time.Now().Add(-1 * time.Hour).UnixMilli()
	}

	if endStr != "" {
		val, err := strconv.ParseInt(endStr, 10, 64)
		if err != nil {
			http.Error(w, "Invalid end timestamp", http.StatusBadRequest)
			return
		}
		end = val
	} else {
		end = time.Now().UnixMilli()
	}

	// Parse labels
	labels := make(map[string]string)
	for k, v := range q {
		if k != "metric" && k != "start" && k != "end" && k != "query" {
			if len(v) > 0 {
				labels[k] = v[0]
			}
		}
	}

	// Check if it's a PromQL-style query
	promQLQuery := q.Get("query")

	var results []storage.QueryResult
	var err error

	if promQLQuery != "" {
		// Use query engine for PromQL-like queries
		results, err = api.engine.Execute(promQLQuery, start, end)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(QueryResponse{
				Status: "error",
				Error:  fmt.Sprintf("Query execution failed: %v", err),
			})
			return
		}
	} else {
		// Simple metric query
		results = api.storage.Query(metricName, labels, start, end)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(QueryResponse{
		Status: "success",
		Data:   results,
	})
}

// HandleMetrics lists all available metrics
func (api *QueryAPI) HandleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	metrics := api.storage.GetAllMetrics()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"metrics": metrics,
		"count":   len(metrics),
	})
}
