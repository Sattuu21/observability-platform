# 🔍 Observability Platform

A high-performance, Prometheus-style metrics observability platform written in Go. Features in-memory time-series storage with disk persistence, PromQL-like query language, and a powerful alerting engine.

## ✨ Features

### 🗄️ Time-Series Database
- **In-memory storage** with optimized data structures for fast queries
- **Disk persistence** with periodic snapshots and recovery
- **Automatic data retention** and pruning
- **Thread-safe** concurrent operations

### 📊 Metric Ingestion
- HTTP API for pushing metrics
- Single and batch metric ingestion
- Support for custom labels (dimensions)
- Automatic timestamping

### 🔎 Query Engine
- **PromQL-like query language**
- Metric selectors with label filtering
- Aggregation functions: `sum`, `avg`, `min`, `max`, `count`, `rate`
- Group-by operations
- Time-range queries

### 🚨 Alert Engine
- Rule-based alerting
- Configurable thresholds and durations
- Multiple comparison operators: `>`, `<`, `==`, `>=`, `<=`
- Alert states: pending, firing, resolved
- Extensible alert handlers

## 🏗️ Architecture

```
┌─────────────────┐
│   HTTP API      │  ← Metric Ingestion & Queries
└────────┬────────┘
         │
┌────────▼────────┐
│  Query Engine   │  ← PromQL Parser & Executor
└────────┬────────┘
         │
┌────────▼────────┐
│ Memory Storage  │  ← In-memory Time-Series DB
└────────┬────────┘
         │
┌────────▼────────┐
│ Disk Storage    │  ← Persistence Layer
└─────────────────┘

┌─────────────────┐
│ Alert Engine    │  ← Monitors metrics and fires alerts
└─────────────────┘
```

## 🚀 Quick Start

### Prerequisites
- Go 1.21 or higher

### Build and Run

```bash
# Build the server
go build -o bin/observability-server ./cmd/server

# Run the server
./bin/observability-server

# With custom options
./bin/observability-server \
  -port=8080 \
  -data-dir=./data \
  -retention=24h \
  -snapshot-interval=5m \
  -alert-interval=30s
```

### Run Tests

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run with verbose output
go test -v ./...
```

## 📚 API Documentation

### Push Single Metric

```bash
POST /metrics/push
Content-Type: application/json

{
  "name": "http_requests_total",
  "labels": {
    "method": "GET",
    "endpoint": "/api/users",
    "status": "200"
  },
  "value": 42,
  "timestamp": 1699564800000  # Optional, defaults to now
}
```

### Push Batch Metrics

```bash
POST /metrics/batch
Content-Type: application/json

{
  "metrics": [
    {
      "name": "http_requests_total",
      "labels": {"method": "GET"},
      "value": 100
    },
    {
      "name": "http_requests_total",
      "labels": {"method": "POST"},
      "value": 50
    }
  ]
}
```

### Query Metrics

#### Simple Query
```bash
GET /query?metric=http_requests_total&start=1699564800000&end=1699568400000
```

#### Query with Labels
```bash
GET /query?metric=http_requests_total&method=GET&status=200
```

#### PromQL-style Aggregation
```bash
# Sum all requests
GET /query?query=sum(http_requests_total)

# Average response time
GET /query?query=avg(response_time_ms)

# Max memory usage
GET /query?query=max(memory_bytes)

# Group by labels
GET /query?query=sum(http_requests_total) by (method, status)
```

### List All Metrics
```bash
GET /metrics
```

### Storage Statistics
```bash
GET /metrics/stats
```

### Alert Management

#### List Alert Rules
```bash
GET /alerts/rules
```

#### List Active Alerts
```bash
GET /alerts/active
```

## 🔥 Example Usage

### Using curl

```bash
# Push some metrics
curl -X POST http://localhost:8080/metrics/push -d '{
  "name": "http_requests_total",
  "labels": {"method": "GET", "endpoint": "/api"},
  "value": 150
}'

curl -X POST http://localhost:8080/metrics/push -d '{
  "name": "http_errors_total",
  "labels": {"method": "POST", "endpoint": "/api"},
  "value": 5
}'

# Query the metrics
curl "http://localhost:8080/query?query=http_requests_total"

# Aggregate across all endpoints
curl "http://localhost:8080/query?query=sum(http_requests_total)"

# Get average by method
curl "http://localhost:8080/query?query=avg(http_requests_total) by (method)"

# Check active alerts
curl http://localhost:8080/alerts/active

# View storage stats
curl http://localhost:8080/metrics/stats
```

### Using Go Client

```go
package main

import (
    "bytes"
    "encoding/json"
    "net/http"
    "time"
)

func pushMetric(name string, labels map[string]string, value float64) error {
    payload := map[string]interface{}{
        "name":   name,
        "labels": labels,
        "value":  value,
    }

    data, _ := json.Marshal(payload)
    resp, err := http.Post(
        "http://localhost:8080/metrics/push",
        "application/json",
        bytes.NewBuffer(data),
    )
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    return nil
}

func main() {
    // Push metrics every second
    for {
        pushMetric("cpu_usage", map[string]string{
            "host": "server1",
        }, 45.5)

        time.Sleep(1 * time.Second)
    }
}
```

## 🎯 Query Language Reference

### Metric Selectors

```promql
# Simple metric
http_requests_total

# With label filtering
http_requests_total{method="GET", status="200"}
```

### Aggregation Functions

```promql
# Sum across all series
sum(http_requests_total)

# Average
avg(response_time_ms)

# Minimum
min(cpu_usage)

# Maximum
max(memory_bytes)

# Count
count(active_connections)

# Rate of change
rate(http_requests_total)
```

### Group By

```promql
# Sum by method
sum(http_requests_total) by (method)

# Average by endpoint and status
avg(response_time_ms) by (endpoint, status)
```

## 🚨 Alert Rules

Alert rules are defined in code and evaluated periodically:

```go
alertEngine.AddRule(&alerts.AlertRule{
    Name:      "high_error_rate",
    Query:     "http_errors_total",
    Operator:  alerts.OpGreaterThan,
    Threshold: 10,
    Duration:  30 * time.Second,
    Labels: map[string]string{
        "severity": "critical",
        "team":     "platform",
    },
    Annotations: map[string]string{
        "summary":     "High error rate detected",
        "description": "Error rate is above 10 per second",
        "runbook":     "https://wiki.example.com/runbooks/high-errors",
    },
})
```

### Alert States

1. **Pending**: Condition met but duration not yet exceeded
2. **Firing**: Condition met for the specified duration
3. **Resolved**: Condition no longer met

## 🎨 Use Cases

### Application Monitoring
```bash
# Track request rates
http_requests_total{service="api", endpoint="/users"}

# Monitor latency
http_request_duration_ms{service="api", percentile="p99"}

# Error rates
http_errors_total{service="api", status="5xx"}
```

### Infrastructure Monitoring
```bash
# CPU usage
cpu_usage_percent{host="server1", core="0"}

# Memory
memory_bytes{host="server1", type="used"}

# Disk I/O
disk_io_bytes{host="server1", device="sda", operation="read"}
```

### Business Metrics
```bash
# Revenue
revenue_usd{product="premium", region="us-west"}

# User signups
user_signups_total{plan="free"}

# Conversion rate
conversion_rate{funnel="checkout"}
```

## 🏆 Why This Project Stands Out for Recruiters

### Systems Design
- ✅ **Scalable architecture** with separation of concerns
- ✅ **Concurrent operations** with proper synchronization
- ✅ **Efficient data structures** for time-series storage
- ✅ **Persistence layer** with snapshot and recovery

### Performance Optimization
- ✅ **In-memory storage** for fast queries
- ✅ **Sorted insertion** for efficient range queries
- ✅ **Concurrent-safe** operations with RWMutex
- ✅ **Background pruning** to manage memory

### Production-Ready Features
- ✅ **Graceful shutdown** with final snapshot
- ✅ **Health checks** and metrics endpoints
- ✅ **Configurable retention** policies
- ✅ **Alert engine** for proactive monitoring
- ✅ **Comprehensive testing**

### Code Quality
- ✅ **Clean architecture** with clear boundaries
- ✅ **Well-documented** code
- ✅ **Extensive tests** with good coverage
- ✅ **Following Go best practices**

## 📂 Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go              # Entry point
├── internal/
│   ├── storage/
│   │   ├── types.go             # Core data structures
│   │   ├── memory.go            # In-memory storage
│   │   ├── disk.go              # Disk persistence
│   │   └── memory_test.go       # Storage tests
│   ├── api/
│   │   ├── ingestion.go         # Metric ingestion API
│   │   └── query.go             # Query API
│   ├── query/
│   │   ├── parser.go            # PromQL parser
│   │   ├── engine.go            # Query executor
│   │   ├── parser_test.go       # Parser tests
│   │   └── engine_test.go       # Engine tests
│   └── alerts/
│       └── engine.go            # Alert engine
├── data/                        # Data directory (created at runtime)
├── go.mod
└── README.md
```

## 🛠️ Configuration Options

| Flag | Default | Description |
|------|---------|-------------|
| `-port` | 8080 | HTTP server port |
| `-data-dir` | ./data | Directory for data persistence |
| `-retention` | 24h | How long to keep metrics |
| `-snapshot-interval` | 5m | How often to save snapshots |
| `-alert-interval` | 30s | How often to evaluate alerts |

## 🔮 Future Enhancements

- [ ] Remote storage backend (e.g., S3)
- [ ] Distributed deployment support
- [ ] Grafana-compatible API
- [ ] Recording rules
- [ ] Histogram and summary metrics
- [ ] Label indexing for faster queries
- [ ] Compression for disk storage
- [ ] Metric federation
- [ ] WebSocket streaming for real-time updates

## 📄 License

MIT License - feel free to use this project for learning and portfolio purposes!

## 🤝 Contributing

This is a portfolio project, but suggestions and improvements are welcome!

---

**Built with ❤️ to demonstrate systems design and Go expertise**
