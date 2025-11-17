package storage

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// MemoryStorage is an in-memory time-series database
type MemoryStorage struct {
	mu      sync.RWMutex
	metrics map[string]*Metric // Key is generated from name + labels
	retention time.Duration      // How long to keep data
}

// NewMemoryStorage creates a new in-memory storage
func NewMemoryStorage(retention time.Duration) *MemoryStorage {
	storage := &MemoryStorage{
		metrics:   make(map[string]*Metric),
		retention: retention,
	}

	// Start background pruning
	go storage.pruneLoop()

	return storage
}

// Insert adds a metric sample
func (ms *MemoryStorage) Insert(name string, labels map[string]string, timestamp int64, value float64) error {
	key := ms.generateKey(name, labels)

	ms.mu.Lock()
	metric, exists := ms.metrics[key]
	if !exists {
		metric = NewMetric(name, labels)
		ms.metrics[key] = metric
	}
	ms.mu.Unlock()

	metric.AddSample(timestamp, value)
	return nil
}

// Query retrieves metrics matching the given criteria
func (ms *MemoryStorage) Query(name string, labels map[string]string, start, end int64) []QueryResult {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	var results []QueryResult

	for _, metric := range ms.metrics {
		if ms.matchesQuery(metric, name, labels) {
			samples := metric.GetSamples(start, end)
			if len(samples) > 0 {
				results = append(results, QueryResult{
					Metric: Metric{
						Name:   metric.Name,
						Labels: metric.Labels,
					},
					Values: samples,
				})
			}
		}
	}

	return results
}

// GetAllMetrics returns all metric names and their label combinations
func (ms *MemoryStorage) GetAllMetrics() []Metric {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	metrics := make([]Metric, 0, len(ms.metrics))
	for _, m := range ms.metrics {
		metrics = append(metrics, Metric{
			Name:   m.Name,
			Labels: m.Labels,
		})
	}
	return metrics
}

// GetMetricByKey retrieves a specific metric by its key
func (ms *MemoryStorage) GetMetricByKey(name string, labels map[string]string) (*Metric, bool) {
	key := ms.generateKey(name, labels)
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	metric, exists := ms.metrics[key]
	return metric, exists
}

// Stats returns storage statistics
func (ms *MemoryStorage) Stats() map[string]interface{} {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	totalSamples := 0
	for _, m := range ms.metrics {
		totalSamples += m.Size()
	}

	return map[string]interface{}{
		"total_metrics":  len(ms.metrics),
		"total_samples":  totalSamples,
		"retention_hours": ms.retention.Hours(),
	}
}

// generateKey creates a unique key for a metric
func (ms *MemoryStorage) generateKey(name string, labels map[string]string) string {
	// Create a deterministic key from name and labels
	labelBytes, _ := json.Marshal(labels)
	return fmt.Sprintf("%s:%s", name, string(labelBytes))
}

// matchesQuery checks if a metric matches query criteria
func (ms *MemoryStorage) matchesQuery(metric *Metric, name string, labels map[string]string) bool {
	// Check name
	if name != "" && metric.Name != name {
		return false
	}

	// Check labels - all query labels must match
	for k, v := range labels {
		if metric.Labels[k] != v {
			return false
		}
	}

	return true
}

// pruneLoop periodically removes old samples
func (ms *MemoryStorage) pruneLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		ms.prune()
	}
}

// prune removes samples older than retention period
func (ms *MemoryStorage) prune() {
	cutoff := time.Now().Add(-ms.retention).UnixMilli()

	ms.mu.RLock()
	metrics := make([]*Metric, 0, len(ms.metrics))
	for _, m := range ms.metrics {
		metrics = append(metrics, m)
	}
	ms.mu.RUnlock()

	totalRemoved := 0
	for _, m := range metrics {
		removed := m.Prune(cutoff)
		totalRemoved += removed
	}

	if totalRemoved > 0 {
		fmt.Printf("Pruned %d old samples\n", totalRemoved)
	}
}
