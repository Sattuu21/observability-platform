package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

// MetricClient is a simple client for pushing metrics
type MetricClient struct {
	baseURL string
	client  *http.Client
}

// NewMetricClient creates a new metric client
func NewMetricClient(baseURL string) *MetricClient {
	return &MetricClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

// PushMetric pushes a single metric
func (mc *MetricClient) PushMetric(name string, labels map[string]string, value float64) error {
	payload := map[string]interface{}{
		"name":   name,
		"labels": labels,
		"value":  value,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := mc.client.Post(
		mc.baseURL+"/metrics/push",
		"application/json",
		bytes.NewBuffer(data),
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	return nil
}

// PushBatch pushes multiple metrics at once
func (mc *MetricClient) PushBatch(metrics []map[string]interface{}) error {
	payload := map[string]interface{}{
		"metrics": metrics,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := mc.client.Post(
		mc.baseURL+"/metrics/batch",
		"application/json",
		bytes.NewBuffer(data),
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	return nil
}

func main() {
	client := NewMetricClient("http://localhost:8080")

	fmt.Println("🚀 Starting metric generator...")
	fmt.Println("Press Ctrl+C to stop")

	// Simulate different types of metrics
	endpoints := []string{"/api/users", "/api/products", "/api/orders", "/health"}
	methods := []string{"GET", "POST", "PUT", "DELETE"}
	statuses := []string{"200", "201", "400", "404", "500"}
	servers := []string{"server1", "server2", "server3"}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// Generate HTTP request metrics
		for i := 0; i < 5; i++ {
			endpoint := endpoints[rand.Intn(len(endpoints))]
			method := methods[rand.Intn(len(methods))]
			status := statuses[rand.Intn(len(statuses))]

			// Request count
			err := client.PushMetric("http_requests_total", map[string]string{
				"method":   method,
				"endpoint": endpoint,
				"status":   status,
			}, float64(rand.Intn(100)+1))

			if err != nil {
				fmt.Printf("❌ Error pushing metric: %v\n", err)
			} else {
				fmt.Printf("✅ Pushed http_requests_total: %s %s -> %s\n", method, endpoint, status)
			}

			// Response time
			client.PushMetric("http_response_time_ms", map[string]string{
				"method":   method,
				"endpoint": endpoint,
			}, float64(rand.Intn(500)+10))

			// Error count (only for 4xx and 5xx)
			if status[0] == '4' || status[0] == '5' {
				client.PushMetric("http_errors_total", map[string]string{
					"method":   method,
					"endpoint": endpoint,
					"status":   status,
				}, float64(rand.Intn(10)))
			}
		}

		// Generate system metrics
		for _, server := range servers {
			// CPU usage
			client.PushMetric("cpu_usage_percent", map[string]string{
				"host": server,
			}, float64(rand.Intn(100)))

			// Memory usage
			client.PushMetric("memory_usage_bytes", map[string]string{
				"host": server,
			}, float64(rand.Int63n(8*1024*1024*1024))) // Up to 8GB

			// Disk I/O
			client.PushMetric("disk_io_bytes", map[string]string{
				"host":      server,
				"operation": "read",
			}, float64(rand.Int63n(1024*1024*100))) // Up to 100MB

			fmt.Printf("📊 Pushed system metrics for %s\n", server)
		}

		// Generate business metrics
		client.PushMetric("active_users", map[string]string{
			"plan": "free",
		}, float64(rand.Intn(1000)))

		client.PushMetric("active_users", map[string]string{
			"plan": "premium",
		}, float64(rand.Intn(500)))

		client.PushMetric("revenue_usd", map[string]string{
			"product": "premium",
		}, float64(rand.Intn(10000)))

		fmt.Println("💰 Pushed business metrics")
		fmt.Println("---")
	}
}
