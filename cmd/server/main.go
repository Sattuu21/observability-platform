package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/observability-platform/metrics/internal/alerts"
	"github.com/observability-platform/metrics/internal/api"
	"github.com/observability-platform/metrics/internal/storage"
)

func main() {
	// Parse command line flags
	port := flag.Int("port", 8080, "HTTP server port")
	dataDir := flag.String("data-dir", "./data", "Data directory for persistence")
	retention := flag.Duration("retention", 24*time.Hour, "Data retention period")
	snapshotInterval := flag.Duration("snapshot-interval", 5*time.Minute, "Snapshot interval")
	alertInterval := flag.Duration("alert-interval", 30*time.Second, "Alert evaluation interval")
	flag.Parse()

	fmt.Println("🚀 Starting Observability Platform...")
	fmt.Printf("Port: %d\n", *port)
	fmt.Printf("Data directory: %s\n", *dataDir)
	fmt.Printf("Retention: %v\n", *retention)

	// Initialize storage
	memStorage := storage.NewMemoryStorage(*retention)
	diskStorage, err := storage.NewDiskStorage(*dataDir)
	if err != nil {
		log.Fatalf("Failed to initialize disk storage: %v", err)
	}

	// Load existing data
	fmt.Println("📂 Loading data from disk...")
	savedMetrics, err := diskStorage.Load()
	if err != nil {
		log.Printf("Warning: Failed to load data: %v", err)
	} else {
		for _, metric := range savedMetrics {
			for _, sample := range metric.Samples {
				memStorage.Insert(metric.Name, metric.Labels, sample.Timestamp, sample.Value)
			}
		}
		fmt.Printf("Loaded %d metrics from disk\n", len(savedMetrics))
	}

	// Start periodic snapshots
	diskStorage.StartPeriodicSave(memStorage, *snapshotInterval)

	// Initialize API handlers
	ingestionAPI := api.NewIngestionAPI(memStorage)
	queryAPI := api.NewQueryAPI(memStorage)

	// Initialize alert engine
	alertEngine := alerts.NewAlertEngine(memStorage, *alertInterval)

	// Add example alert handler
	alertEngine.AddHandler(func(alert *alerts.Alert) {
		fmt.Printf("📧 Alert Handler: %s is %s (value: %.2f)\n",
			alert.Rule.Name, alert.State, alert.Value)
		// Here you could send emails, webhooks, etc.
	})

	// Add some example alert rules
	alertEngine.AddRule(&alerts.AlertRule{
		Name:      "high_request_rate",
		Query:     "http_requests_total",
		Operator:  alerts.OpGreaterThan,
		Threshold: 1000,
		Duration:  1 * time.Minute,
		Labels: map[string]string{
			"severity": "warning",
		},
		Annotations: map[string]string{
			"summary":     "High request rate detected",
			"description": "Request rate is above 1000",
		},
	})

	alertEngine.AddRule(&alerts.AlertRule{
		Name:      "high_error_rate",
		Query:     "http_errors_total",
		Operator:  alerts.OpGreaterThan,
		Threshold: 10,
		Duration:  30 * time.Second,
		Labels: map[string]string{
			"severity": "critical",
		},
		Annotations: map[string]string{
			"summary":     "High error rate detected",
			"description": "Error rate is above 10",
		},
	})

	alertEngine.Start()

	// Setup HTTP routes
	http.HandleFunc("/metrics/push", ingestionAPI.HandlePush)
	http.HandleFunc("/metrics/batch", ingestionAPI.HandleBatchPush)
	http.HandleFunc("/metrics/stats", ingestionAPI.HandleStats)
	http.HandleFunc("/query", queryAPI.HandleQuery)
	http.HandleFunc("/metrics", queryAPI.HandleMetrics)
	http.HandleFunc("/alerts/rules", handleAlertRules(alertEngine))
	http.HandleFunc("/alerts/active", handleActiveAlerts(alertEngine))
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/", handleRoot)

	// Start HTTP server
	addr := fmt.Sprintf(":%d", *port)
	fmt.Printf("🌐 Server listening on http://localhost%s\n", addr)
	fmt.Println("\nEndpoints:")
	fmt.Println("  POST   /metrics/push      - Push single metric")
	fmt.Println("  POST   /metrics/batch     - Push batch metrics")
	fmt.Println("  GET    /metrics/stats     - Storage statistics")
	fmt.Println("  GET    /query             - Query metrics")
	fmt.Println("  GET    /metrics           - List all metrics")
	fmt.Println("  GET    /alerts/rules      - List alert rules")
	fmt.Println("  GET    /alerts/active     - List active alerts")
	fmt.Println("  GET    /health            - Health check")
	fmt.Println()

	// Setup graceful shutdown
	go func() {
		if err := http.ListenAndServe(addr, nil); err != nil {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	fmt.Println("\n🛑 Shutting down...")
	alertEngine.Stop()

	// Save final snapshot
	fmt.Println("💾 Saving final snapshot...")
	metrics := memStorage.GetAllMetrics()
	if err := diskStorage.Save(metrics); err != nil {
		log.Printf("Error saving final snapshot: %v", err)
	}

	fmt.Println("✅ Shutdown complete")
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html")
	html := `
<!DOCTYPE html>
<html>
<head>
	<title>Observability Platform</title>
	<style>
		body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
		h1 { color: #333; }
		.endpoint { background: #f5f5f5; padding: 10px; margin: 10px 0; border-radius: 5px; }
		.method { font-weight: bold; color: #0066cc; }
		code { background: #eee; padding: 2px 5px; border-radius: 3px; }
	</style>
</head>
<body>
	<h1>🔍 Observability Platform</h1>
	<p>A Prometheus-style metrics platform with time-series storage and PromQL-like queries.</p>

	<h2>API Endpoints</h2>

	<div class="endpoint">
		<span class="method">POST</span> <code>/metrics/push</code>
		<p>Push a single metric</p>
	</div>

	<div class="endpoint">
		<span class="method">POST</span> <code>/metrics/batch</code>
		<p>Push multiple metrics in batch</p>
	</div>

	<div class="endpoint">
		<span class="method">GET</span> <code>/query?query=...</code>
		<p>Query metrics with PromQL-like syntax</p>
	</div>

	<div class="endpoint">
		<span class="method">GET</span> <code>/metrics</code>
		<p>List all available metrics</p>
	</div>

	<div class="endpoint">
		<span class="method">GET</span> <code>/metrics/stats</code>
		<p>Get storage statistics</p>
	</div>

	<div class="endpoint">
		<span class="method">GET</span> <code>/alerts/rules</code>
		<p>List all alert rules</p>
	</div>

	<div class="endpoint">
		<span class="method">GET</span> <code>/alerts/active</code>
		<p>List currently firing alerts</p>
	</div>

	<h2>Example Usage</h2>
	<pre>
# Push a metric
curl -X POST http://localhost:8080/metrics/push -d '{
  "name": "http_requests_total",
  "labels": {"method": "GET", "endpoint": "/api"},
  "value": 42
}'

# Query metrics
curl "http://localhost:8080/query?query=http_requests_total"

# Query with aggregation
curl "http://localhost:8080/query?query=sum(http_requests_total)"
	</pre>
</body>
</html>
	`
	w.Write([]byte(html))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func handleAlertRules(engine *alerts.AlertEngine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rules := engine.GetRules()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "success",
			"rules":  rules,
			"count":  len(rules),
		})
	}
}

func handleActiveAlerts(engine *alerts.AlertEngine) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		alerts := engine.GetActiveAlerts()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "success",
			"alerts": alerts,
			"count":  len(alerts),
		})
	}
}
