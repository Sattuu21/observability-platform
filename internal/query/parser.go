package query

import (
	"fmt"
	"regexp"
	"strings"
)

// QueryType represents the type of query
type QueryType string

const (
	QueryTypeInstant    QueryType = "instant"
	QueryTypeRange      QueryType = "range"
	QueryTypeAggregation QueryType = "aggregation"
)

// AggregationType represents aggregation functions
type AggregationType string

const (
	AggSum   AggregationType = "sum"
	AggAvg   AggregationType = "avg"
	AggMin   AggregationType = "min"
	AggMax   AggregationType = "max"
	AggCount AggregationType = "count"
	AggRate  AggregationType = "rate"
)

// Query represents a parsed query
type Query struct {
	Type        QueryType
	MetricName  string
	Labels      map[string]string
	Aggregation *Aggregation
}

// Aggregation represents an aggregation operation
type Aggregation struct {
	Type   AggregationType
	GroupBy []string
}

// Parser parses PromQL-like queries
type Parser struct{}

// NewParser creates a new parser
func NewParser() *Parser {
	return &Parser{}
}

// Parse parses a PromQL-like query string
// Supported formats:
// - metric_name{label="value"}
// - sum(metric_name{label="value"})
// - avg(metric_name) by (label1, label2)
// - rate(metric_name[5m])
func (p *Parser) Parse(queryStr string) (*Query, error) {
	queryStr = strings.TrimSpace(queryStr)

	if queryStr == "" {
		return nil, fmt.Errorf("empty query")
	}

	query := &Query{
		Type:   QueryTypeInstant,
		Labels: make(map[string]string),
	}

	// Check for aggregation functions
	aggPattern := regexp.MustCompile(`^(sum|avg|min|max|count|rate)\s*\((.+?)\)(.*)$`)
	matches := aggPattern.FindStringSubmatch(queryStr)

	if matches != nil {
		// Parse aggregation
		aggType := AggregationType(matches[1])
		innerQuery := matches[2]
		groupByClause := strings.TrimSpace(matches[3])

		query.Type = QueryTypeAggregation
		query.Aggregation = &Aggregation{
			Type: aggType,
		}

		// Parse group by clause
		if groupByClause != "" {
			groupByPattern := regexp.MustCompile(`by\s*\(([^)]+)\)`)
			groupByMatches := groupByPattern.FindStringSubmatch(groupByClause)
			if groupByMatches != nil {
				labels := strings.Split(groupByMatches[1], ",")
				for _, label := range labels {
					query.Aggregation.GroupBy = append(query.Aggregation.GroupBy, strings.TrimSpace(label))
				}
			}
		}

		// Parse the inner query (metric name and labels)
		if err := p.parseMetricSelector(innerQuery, query); err != nil {
			return nil, err
		}
	} else {
		// Parse simple metric selector
		if err := p.parseMetricSelector(queryStr, query); err != nil {
			return nil, err
		}
	}

	return query, nil
}

// parseMetricSelector parses metric_name{label="value"} format
func (p *Parser) parseMetricSelector(selector string, query *Query) error {
	selector = strings.TrimSpace(selector)

	// Check for label selectors
	labelPattern := regexp.MustCompile(`^([a-zA-Z_][a-zA-Z0-9_]*)\s*\{([^}]*)\}$`)
	matches := labelPattern.FindStringSubmatch(selector)

	if matches != nil {
		// Metric with labels
		query.MetricName = matches[1]
		labelsStr := matches[2]

		// Parse individual labels
		if labelsStr != "" {
			labels := strings.Split(labelsStr, ",")
			for _, label := range labels {
				parts := strings.Split(label, "=")
				if len(parts) != 2 {
					return fmt.Errorf("invalid label format: %s", label)
				}
				key := strings.TrimSpace(parts[0])
				value := strings.Trim(strings.TrimSpace(parts[1]), `"`)
				query.Labels[key] = value
			}
		}
	} else {
		// Simple metric name
		metricPattern := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
		if !metricPattern.MatchString(selector) {
			return fmt.Errorf("invalid metric name: %s", selector)
		}
		query.MetricName = selector
	}

	return nil
}

// Validate validates a parsed query
func (q *Query) Validate() error {
	if q.MetricName == "" {
		return fmt.Errorf("metric name is required")
	}

	if q.Aggregation != nil {
		validAggs := map[AggregationType]bool{
			AggSum:   true,
			AggAvg:   true,
			AggMin:   true,
			AggMax:   true,
			AggCount: true,
			AggRate:  true,
		}

		if !validAggs[q.Aggregation.Type] {
			return fmt.Errorf("invalid aggregation type: %s", q.Aggregation.Type)
		}
	}

	return nil
}
