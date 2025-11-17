package storage

import (
	"sync"
)

// Sample represents a single metric sample at a point in time
type Sample struct {
	Timestamp int64   // Unix timestamp in milliseconds
	Value     float64 // Metric value
}

// Metric represents a time series with labels
type Metric struct {
	Name   string            // Metric name (e.g., "http_requests_total")
	Labels map[string]string // Label key-value pairs
	mu     sync.RWMutex
	samples []Sample // Sorted by timestamp
}

// MetricIdentifier uniquely identifies a time series
type MetricIdentifier struct {
	Name   string
	Labels map[string]string
}

// QueryResult represents the result of a query
type QueryResult struct {
	Metric Metric
	Values []Sample
}

// NewMetric creates a new metric
func NewMetric(name string, labels map[string]string) *Metric {
	return &Metric{
		Name:    name,
		Labels:  labels,
		samples: make([]Sample, 0, 100),
	}
}

// AddSample adds a sample to the metric
func (m *Metric) AddSample(timestamp int64, value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	sample := Sample{
		Timestamp: timestamp,
		Value:     value,
	}

	// Insert in sorted order (by timestamp)
	insertIdx := len(m.samples)
	for i := len(m.samples) - 1; i >= 0; i-- {
		if m.samples[i].Timestamp <= timestamp {
			insertIdx = i + 1
			break
		}
	}

	if insertIdx == len(m.samples) {
		m.samples = append(m.samples, sample)
	} else {
		m.samples = append(m.samples[:insertIdx+1], m.samples[insertIdx:]...)
		m.samples[insertIdx] = sample
	}
}

// GetSamples returns samples within a time range
func (m *Metric) GetSamples(start, end int64) []Sample {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var result []Sample
	for _, s := range m.samples {
		if s.Timestamp >= start && s.Timestamp <= end {
			result = append(result, s)
		}
	}
	return result
}

// GetLatestValue returns the most recent sample
func (m *Metric) GetLatestValue() (Sample, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.samples) == 0 {
		return Sample{}, false
	}
	return m.samples[len(m.samples)-1], true
}

// Prune removes samples older than the given timestamp
func (m *Metric) Prune(before int64) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	cutoff := 0
	for i, s := range m.samples {
		if s.Timestamp >= before {
			cutoff = i
			break
		}
	}

	removed := cutoff
	if cutoff > 0 {
		m.samples = m.samples[cutoff:]
	}
	return removed
}

// Size returns the number of samples
func (m *Metric) Size() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.samples)
}
