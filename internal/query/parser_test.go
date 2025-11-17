package query

import (
	"testing"
)

func TestParser_ParseSimpleMetric(t *testing.T) {
	parser := NewParser()

	query, err := parser.Parse("http_requests_total")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if query.MetricName != "http_requests_total" {
		t.Errorf("Expected metric name 'http_requests_total', got '%s'", query.MetricName)
	}

	if query.Type != QueryTypeInstant {
		t.Errorf("Expected instant query type, got %s", query.Type)
	}
}

func TestParser_ParseWithLabels(t *testing.T) {
	parser := NewParser()

	query, err := parser.Parse(`http_requests_total{method="GET", status="200"}`)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if query.MetricName != "http_requests_total" {
		t.Errorf("Expected metric name 'http_requests_total', got '%s'", query.MetricName)
	}

	if len(query.Labels) != 2 {
		t.Fatalf("Expected 2 labels, got %d", len(query.Labels))
	}

	if query.Labels["method"] != "GET" {
		t.Errorf("Expected method=GET, got %s", query.Labels["method"])
	}

	if query.Labels["status"] != "200" {
		t.Errorf("Expected status=200, got %s", query.Labels["status"])
	}
}

func TestParser_ParseSum(t *testing.T) {
	parser := NewParser()

	query, err := parser.Parse("sum(http_requests_total)")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if query.Type != QueryTypeAggregation {
		t.Errorf("Expected aggregation query type, got %s", query.Type)
	}

	if query.Aggregation == nil {
		t.Fatal("Expected aggregation to be set")
	}

	if query.Aggregation.Type != AggSum {
		t.Errorf("Expected sum aggregation, got %s", query.Aggregation.Type)
	}

	if query.MetricName != "http_requests_total" {
		t.Errorf("Expected metric name 'http_requests_total', got '%s'", query.MetricName)
	}
}

func TestParser_ParseAggregationWithGroupBy(t *testing.T) {
	parser := NewParser()

	query, err := parser.Parse("avg(http_requests_total{status=\"200\"}) by (method, endpoint)")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if query.Type != QueryTypeAggregation {
		t.Errorf("Expected aggregation query type, got %s", query.Type)
	}

	if query.Aggregation.Type != AggAvg {
		t.Errorf("Expected avg aggregation, got %s", query.Aggregation.Type)
	}

	if len(query.Aggregation.GroupBy) != 2 {
		t.Fatalf("Expected 2 group by labels, got %d", len(query.Aggregation.GroupBy))
	}

	if query.Aggregation.GroupBy[0] != "method" || query.Aggregation.GroupBy[1] != "endpoint" {
		t.Errorf("Unexpected group by labels: %v", query.Aggregation.GroupBy)
	}
}

func TestParser_ParseMax(t *testing.T) {
	parser := NewParser()

	query, err := parser.Parse("max(memory_usage)")
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if query.Aggregation.Type != AggMax {
		t.Errorf("Expected max aggregation, got %s", query.Aggregation.Type)
	}
}

func TestParser_InvalidQuery(t *testing.T) {
	parser := NewParser()

	testCases := []string{
		"",
		"123invalid",
		"metric{invalid label}",
	}

	for _, tc := range testCases {
		_, err := parser.Parse(tc)
		if err == nil {
			t.Errorf("Expected error for query '%s', but got none", tc)
		}
	}
}
