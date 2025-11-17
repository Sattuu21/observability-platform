package storage

import (
	"testing"
	"time"
)

func TestMemoryStorage_Insert(t *testing.T) {
	storage := NewMemoryStorage(1 * time.Hour)

	err := storage.Insert("test_metric", map[string]string{"label": "value"}, time.Now().UnixMilli(), 42.0)
	if err != nil {
		t.Fatalf("Failed to insert metric: %v", err)
	}

	stats := storage.Stats()
	if stats["total_metrics"].(int) != 1 {
		t.Errorf("Expected 1 metric, got %d", stats["total_metrics"])
	}
}

func TestMemoryStorage_Query(t *testing.T) {
	storage := NewMemoryStorage(1 * time.Hour)

	now := time.Now().UnixMilli()
	storage.Insert("http_requests", map[string]string{"method": "GET"}, now, 100.0)
	storage.Insert("http_requests", map[string]string{"method": "POST"}, now, 50.0)

	// Query all http_requests
	results := storage.Query("http_requests", nil, now-1000, now+1000)
	if len(results) != 2 {
		t.Errorf("Expected 2 results, got %d", len(results))
	}

	// Query with label filter
	results = storage.Query("http_requests", map[string]string{"method": "GET"}, now-1000, now+1000)
	if len(results) != 1 {
		t.Errorf("Expected 1 result, got %d", len(results))
	}

	if results[0].Values[0].Value != 100.0 {
		t.Errorf("Expected value 100.0, got %f", results[0].Values[0].Value)
	}
}

func TestMetric_AddSample(t *testing.T) {
	metric := NewMetric("test", map[string]string{})

	metric.AddSample(1000, 10.0)
	metric.AddSample(2000, 20.0)
	metric.AddSample(1500, 15.0) // Out of order

	samples := metric.GetSamples(0, 3000)
	if len(samples) != 3 {
		t.Fatalf("Expected 3 samples, got %d", len(samples))
	}

	// Verify sorted order
	if samples[0].Timestamp != 1000 || samples[1].Timestamp != 1500 || samples[2].Timestamp != 2000 {
		t.Error("Samples not in sorted order")
	}
}

func TestMetric_Prune(t *testing.T) {
	metric := NewMetric("test", map[string]string{})

	metric.AddSample(1000, 10.0)
	metric.AddSample(2000, 20.0)
	metric.AddSample(3000, 30.0)

	removed := metric.Prune(2500)
	if removed != 2 {
		t.Errorf("Expected to remove 2 samples, removed %d", removed)
	}

	if metric.Size() != 1 {
		t.Errorf("Expected 1 sample remaining, got %d", metric.Size())
	}
}

func TestMemoryStorage_Concurrent(t *testing.T) {
	storage := NewMemoryStorage(1 * time.Hour)

	// Concurrent inserts
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(id int) {
			for j := 0; j < 100; j++ {
				storage.Insert("concurrent_metric",
					map[string]string{"id": string(rune(id))},
					time.Now().UnixMilli(),
					float64(j))
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	stats := storage.Stats()
	if stats["total_samples"].(int) != 1000 {
		t.Errorf("Expected 1000 samples, got %d", stats["total_samples"])
	}
}
