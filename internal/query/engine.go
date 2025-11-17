package query

import (
	"fmt"
	"math"

	"github.com/observability-platform/metrics/internal/storage"
)

// Engine executes queries
type Engine struct {
	storage *storage.MemoryStorage
	parser  *Parser
}

// NewEngine creates a new query engine
func NewEngine(storage *storage.MemoryStorage) *Engine {
	return &Engine{
		storage: storage,
		parser:  NewParser(),
	}
}

// Execute executes a query and returns results
func (e *Engine) Execute(queryStr string, start, end int64) ([]storage.QueryResult, error) {
	// Parse query
	query, err := e.parser.Parse(queryStr)
	if err != nil {
		return nil, fmt.Errorf("parse error: %w", err)
	}

	// Validate query
	if err := query.Validate(); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Execute based on query type
	switch query.Type {
	case QueryTypeInstant, QueryTypeRange:
		return e.executeSimple(query, start, end)
	case QueryTypeAggregation:
		return e.executeAggregation(query, start, end)
	default:
		return nil, fmt.Errorf("unsupported query type: %s", query.Type)
	}
}

// executeSimple executes a simple metric query
func (e *Engine) executeSimple(query *Query, start, end int64) ([]storage.QueryResult, error) {
	return e.storage.Query(query.MetricName, query.Labels, start, end), nil
}

// executeAggregation executes an aggregation query
func (e *Engine) executeAggregation(query *Query, start, end int64) ([]storage.QueryResult, error) {
	// Get base results
	results := e.storage.Query(query.MetricName, query.Labels, start, end)

	if len(results) == 0 {
		return results, nil
	}

	// Group results if needed
	var grouped map[string][]storage.QueryResult
	if len(query.Aggregation.GroupBy) > 0 {
		grouped = e.groupResults(results, query.Aggregation.GroupBy)
	} else {
		// Single group for all results
		grouped = map[string][]storage.QueryResult{
			"": results,
		}
	}

	// Apply aggregation to each group
	aggregated := make([]storage.QueryResult, 0, len(grouped))
	for groupKey, groupResults := range grouped {
		result, err := e.aggregate(groupResults, query.Aggregation.Type)
		if err != nil {
			return nil, err
		}

		// Set group labels
		if groupKey != "" {
			// Parse group key back to labels (simplified)
			result.Metric.Labels = e.parseGroupKey(groupKey, query.Aggregation.GroupBy, groupResults)
		}

		aggregated = append(aggregated, result)
	}

	return aggregated, nil
}

// groupResults groups results by specified labels
func (e *Engine) groupResults(results []storage.QueryResult, groupBy []string) map[string][]storage.QueryResult {
	groups := make(map[string][]storage.QueryResult)

	for _, result := range results {
		// Create group key from specified labels
		key := e.makeGroupKey(result.Metric.Labels, groupBy)
		groups[key] = append(groups[key], result)
	}

	return groups
}

// makeGroupKey creates a group key from labels
func (e *Engine) makeGroupKey(labels map[string]string, groupBy []string) string {
	if len(groupBy) == 0 {
		return ""
	}

	key := ""
	for _, label := range groupBy {
		if val, ok := labels[label]; ok {
			if key != "" {
				key += ","
			}
			key += fmt.Sprintf("%s=%s", label, val)
		}
	}
	return key
}

// parseGroupKey extracts labels from group key
func (e *Engine) parseGroupKey(groupKey string, groupBy []string, results []storage.QueryResult) map[string]string {
	labels := make(map[string]string)

	if len(results) > 0 {
		// Use labels from first result as base
		for k, v := range results[0].Metric.Labels {
			for _, gb := range groupBy {
				if k == gb {
					labels[k] = v
					break
				}
			}
		}
	}

	return labels
}

// aggregate applies aggregation function to results
func (e *Engine) aggregate(results []storage.QueryResult, aggType AggregationType) (storage.QueryResult, error) {
	if len(results) == 0 {
		return storage.QueryResult{}, fmt.Errorf("no results to aggregate")
	}

	// Collect all samples across all results
	allSamples := make([]storage.Sample, 0)
	for _, result := range results {
		allSamples = append(allSamples, result.Values...)
	}

	if len(allSamples) == 0 {
		return storage.QueryResult{}, fmt.Errorf("no samples to aggregate")
	}

	var aggregatedSamples []storage.Sample

	switch aggType {
	case AggSum:
		aggregatedSamples = e.aggregateSum(allSamples)
	case AggAvg:
		aggregatedSamples = e.aggregateAvg(allSamples)
	case AggMin:
		aggregatedSamples = e.aggregateMin(allSamples)
	case AggMax:
		aggregatedSamples = e.aggregateMax(allSamples)
	case AggCount:
		aggregatedSamples = e.aggregateCount(allSamples)
	case AggRate:
		aggregatedSamples = e.aggregateRate(allSamples)
	default:
		return storage.QueryResult{}, fmt.Errorf("unsupported aggregation: %s", aggType)
	}

	return storage.QueryResult{
		Metric: results[0].Metric,
		Values: aggregatedSamples,
	}, nil
}

// Aggregation implementations

func (e *Engine) aggregateSum(samples []storage.Sample) []storage.Sample {
	byTimestamp := e.groupByTimestamp(samples)
	result := make([]storage.Sample, 0, len(byTimestamp))

	for ts, values := range byTimestamp {
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		result = append(result, storage.Sample{Timestamp: ts, Value: sum})
	}

	return result
}

func (e *Engine) aggregateAvg(samples []storage.Sample) []storage.Sample {
	byTimestamp := e.groupByTimestamp(samples)
	result := make([]storage.Sample, 0, len(byTimestamp))

	for ts, values := range byTimestamp {
		sum := 0.0
		for _, v := range values {
			sum += v
		}
		avg := sum / float64(len(values))
		result = append(result, storage.Sample{Timestamp: ts, Value: avg})
	}

	return result
}

func (e *Engine) aggregateMin(samples []storage.Sample) []storage.Sample {
	byTimestamp := e.groupByTimestamp(samples)
	result := make([]storage.Sample, 0, len(byTimestamp))

	for ts, values := range byTimestamp {
		min := math.Inf(1)
		for _, v := range values {
			if v < min {
				min = v
			}
		}
		result = append(result, storage.Sample{Timestamp: ts, Value: min})
	}

	return result
}

func (e *Engine) aggregateMax(samples []storage.Sample) []storage.Sample {
	byTimestamp := e.groupByTimestamp(samples)
	result := make([]storage.Sample, 0, len(byTimestamp))

	for ts, values := range byTimestamp {
		max := math.Inf(-1)
		for _, v := range values {
			if v > max {
				max = v
			}
		}
		result = append(result, storage.Sample{Timestamp: ts, Value: max})
	}

	return result
}

func (e *Engine) aggregateCount(samples []storage.Sample) []storage.Sample {
	byTimestamp := e.groupByTimestamp(samples)
	result := make([]storage.Sample, 0, len(byTimestamp))

	for ts, values := range byTimestamp {
		result = append(result, storage.Sample{Timestamp: ts, Value: float64(len(values))})
	}

	return result
}

func (e *Engine) aggregateRate(samples []storage.Sample) []storage.Sample {
	if len(samples) < 2 {
		return samples
	}

	// Sort by timestamp
	// For simplicity, assume samples are already sorted

	result := make([]storage.Sample, 0, len(samples)-1)
	for i := 1; i < len(samples); i++ {
		prev := samples[i-1]
		curr := samples[i]

		timeDiff := float64(curr.Timestamp-prev.Timestamp) / 1000.0 // Convert to seconds
		if timeDiff > 0 {
			rate := (curr.Value - prev.Value) / timeDiff
			result = append(result, storage.Sample{
				Timestamp: curr.Timestamp,
				Value:     rate,
			})
		}
	}

	return result
}

// groupByTimestamp groups sample values by timestamp
func (e *Engine) groupByTimestamp(samples []storage.Sample) map[int64][]float64 {
	groups := make(map[int64][]float64)

	for _, sample := range samples {
		groups[sample.Timestamp] = append(groups[sample.Timestamp], sample.Value)
	}

	return groups
}
