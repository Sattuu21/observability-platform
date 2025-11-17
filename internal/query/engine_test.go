package query

import (
	"testing"
	"time"

	"github.com/observability-platform/metrics/internal/storage"
)

func TestEngine_ExecuteSimple(t *testing.T) {
	memStorage := storage.NewMemoryStorage(1 * time.Hour)
	engine := NewEngine(memStorage)

	// Insert test data
	now := time.Now().UnixMilli()
	memStorage.Insert("test_metric", map[string]string{"env": "prod"}, now, 100.0)

	results, err := engine.Execute("test_metric", now-1000, now+1000)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}

	if results[0].Values[0].Value != 100.0 {
		t.Errorf("Expected value 100.0, got %f", results[0].Values[0].Value)
	}
}

func TestEngine_ExecuteSum(t *testing.T) {
	memStorage := storage.NewMemoryStorage(1 * time.Hour)
	engine := NewEngine(memStorage)

	// Insert test data
	now := time.Now().UnixMilli()
	memStorage.Insert("requests", map[string]string{"server": "A"}, now, 100.0)
	memStorage.Insert("requests", map[string]string{"server": "B"}, now, 200.0)

	results, err := engine.Execute("sum(requests)", now-1000, now+1000)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}

	if results[0].Values[0].Value != 300.0 {
		t.Errorf("Expected sum 300.0, got %f", results[0].Values[0].Value)
	}
}

func TestEngine_ExecuteAvg(t *testing.T) {
	memStorage := storage.NewMemoryStorage(1 * time.Hour)
	engine := NewEngine(memStorage)

	now := time.Now().UnixMilli()
	memStorage.Insert("cpu", map[string]string{}, now, 50.0)
	memStorage.Insert("cpu", map[string]string{}, now, 70.0)

	results, err := engine.Execute("avg(cpu)", now-1000, now+1000)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}

	if results[0].Values[0].Value != 60.0 {
		t.Errorf("Expected avg 60.0, got %f", results[0].Values[0].Value)
	}
}

func TestEngine_ExecuteMax(t *testing.T) {
	memStorage := storage.NewMemoryStorage(1 * time.Hour)
	engine := NewEngine(memStorage)

	now := time.Now().UnixMilli()
	memStorage.Insert("temp", map[string]string{}, now, 25.5)
	memStorage.Insert("temp", map[string]string{}, now, 30.2)
	memStorage.Insert("temp", map[string]string{}, now, 27.8)

	results, err := engine.Execute("max(temp)", now-1000, now+1000)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if results[0].Values[0].Value != 30.2 {
		t.Errorf("Expected max 30.2, got %f", results[0].Values[0].Value)
	}
}

func TestEngine_ExecuteMin(t *testing.T) {
	memStorage := storage.NewMemoryStorage(1 * time.Hour)
	engine := NewEngine(memStorage)

	now := time.Now().UnixMilli()
	memStorage.Insert("latency", map[string]string{}, now, 100.0)
	memStorage.Insert("latency", map[string]string{}, now, 50.0)
	memStorage.Insert("latency", map[string]string{}, now, 75.0)

	results, err := engine.Execute("min(latency)", now-1000, now+1000)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if results[0].Values[0].Value != 50.0 {
		t.Errorf("Expected min 50.0, got %f", results[0].Values[0].Value)
	}
}
