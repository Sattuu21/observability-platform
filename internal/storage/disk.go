package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// DiskStorage handles persistence of time-series data
type DiskStorage struct {
	dataDir string
	mu      sync.RWMutex
}

// SerializedMetric represents a metric in serialized form
type SerializedMetric struct {
	Name    string            `json:"name"`
	Labels  map[string]string `json:"labels"`
	Samples []Sample          `json:"samples"`
}

// NewDiskStorage creates a new disk storage handler
func NewDiskStorage(dataDir string) (*DiskStorage, error) {
	// Create data directory if it doesn't exist
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create data directory: %w", err)
	}

	return &DiskStorage{
		dataDir: dataDir,
	}, nil
}

// Save persists all metrics to disk
func (ds *DiskStorage) Save(metrics []Metric) error {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	timestamp := time.Now().Unix()
	filename := filepath.Join(ds.dataDir, fmt.Sprintf("snapshot_%d.json", timestamp))

	serialized := make([]SerializedMetric, len(metrics))
	for i, m := range metrics {
		serialized[i] = SerializedMetric{
			Name:    m.Name,
			Labels:  m.Labels,
			Samples: m.GetSamples(0, time.Now().UnixMilli()),
		}
	}

	data, err := json.MarshalIndent(serialized, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal metrics: %w", err)
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		return fmt.Errorf("failed to write snapshot: %w", err)
	}

	// Create a symlink to the latest snapshot
	latestLink := filepath.Join(ds.dataDir, "latest.json")
	os.Remove(latestLink) // Remove old symlink if exists
	if err := os.Symlink(filename, latestLink); err != nil {
		// Fallback: just copy the file if symlink fails
		if err := os.WriteFile(latestLink, data, 0644); err != nil {
			return fmt.Errorf("failed to create latest snapshot: %w", err)
		}
	}

	return nil
}

// Load restores metrics from the latest snapshot
func (ds *DiskStorage) Load() ([]SerializedMetric, error) {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	latestFile := filepath.Join(ds.dataDir, "latest.json")

	data, err := os.ReadFile(latestFile)
	if err != nil {
		if os.IsNotExist(err) {
			// No snapshot exists yet, return empty
			return []SerializedMetric{}, nil
		}
		return nil, fmt.Errorf("failed to read snapshot: %w", err)
	}

	var metrics []SerializedMetric
	if err := json.Unmarshal(data, &metrics); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metrics: %w", err)
	}

	return metrics, nil
}

// StartPeriodicSave starts a background goroutine that saves snapshots periodically
func (ds *DiskStorage) StartPeriodicSave(storage *MemoryStorage, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			metrics := storage.GetAllMetrics()
			if err := ds.Save(metrics); err != nil {
				fmt.Printf("Error saving snapshot: %v\n", err)
			} else {
				fmt.Printf("Saved snapshot with %d metrics\n", len(metrics))
			}
		}
	}()
}

// CleanupOldSnapshots removes snapshots older than the specified duration
func (ds *DiskStorage) CleanupOldSnapshots(maxAge time.Duration) error {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	entries, err := os.ReadDir(ds.dataDir)
	if err != nil {
		return fmt.Errorf("failed to read data directory: %w", err)
	}

	cutoff := time.Now().Add(-maxAge)
	removed := 0

	for _, entry := range entries {
		if entry.IsDir() || entry.Name() == "latest.json" {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		if info.ModTime().Before(cutoff) {
			path := filepath.Join(ds.dataDir, entry.Name())
			if err := os.Remove(path); err != nil {
				fmt.Printf("Failed to remove old snapshot %s: %v\n", entry.Name(), err)
			} else {
				removed++
			}
		}
	}

	if removed > 0 {
		fmt.Printf("Cleaned up %d old snapshots\n", removed)
	}

	return nil
}
