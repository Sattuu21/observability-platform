package alerts

import (
	"fmt"
	"sync"
	"time"

	"github.com/observability-platform/metrics/internal/query"
	"github.com/observability-platform/metrics/internal/storage"
)

// AlertState represents the state of an alert
type AlertState string

const (
	StatePending  AlertState = "pending"
	StateFiring   AlertState = "firing"
	StateResolved AlertState = "resolved"
)

// ComparisonOperator defines how to compare values
type ComparisonOperator string

const (
	OpGreaterThan    ComparisonOperator = ">"
	OpLessThan       ComparisonOperator = "<"
	OpEquals         ComparisonOperator = "=="
	OpGreaterOrEqual ComparisonOperator = ">="
	OpLessOrEqual    ComparisonOperator = "<="
)

// AlertRule defines an alerting rule
type AlertRule struct {
	Name        string             // Rule name
	Query       string             // PromQL-like query
	Operator    ComparisonOperator // Comparison operator
	Threshold   float64            // Threshold value
	Duration    time.Duration      // How long condition must be true
	Labels      map[string]string  // Additional labels
	Annotations map[string]string  // Annotations (e.g., description, summary)
}

// Alert represents an active alert
type Alert struct {
	Rule        *AlertRule
	State       AlertState
	ActiveSince time.Time
	Value       float64
	Labels      map[string]string
}

// AlertEngine manages alert rules and firing alerts
type AlertEngine struct {
	mu             sync.RWMutex
	rules          map[string]*AlertRule
	activeAlerts   map[string]*Alert
	storage        *storage.MemoryStorage
	queryEngine    *query.Engine
	evaluationInterval time.Duration
	stopChan       chan struct{}
	handlers       []AlertHandler
}

// AlertHandler is called when alerts fire or resolve
type AlertHandler func(alert *Alert)

// NewAlertEngine creates a new alert engine
func NewAlertEngine(storage *storage.MemoryStorage, evaluationInterval time.Duration) *AlertEngine {
	return &AlertEngine{
		rules:          make(map[string]*AlertRule),
		activeAlerts:   make(map[string]*Alert),
		storage:        storage,
		queryEngine:    query.NewEngine(storage),
		evaluationInterval: evaluationInterval,
		stopChan:       make(chan struct{}),
		handlers:       make([]AlertHandler, 0),
	}
}

// AddRule adds an alert rule
func (ae *AlertEngine) AddRule(rule *AlertRule) error {
	ae.mu.Lock()
	defer ae.mu.Unlock()

	if rule.Name == "" {
		return fmt.Errorf("rule name cannot be empty")
	}

	if rule.Query == "" {
		return fmt.Errorf("rule query cannot be empty")
	}

	ae.rules[rule.Name] = rule
	return nil
}

// RemoveRule removes an alert rule
func (ae *AlertEngine) RemoveRule(name string) {
	ae.mu.Lock()
	defer ae.mu.Unlock()

	delete(ae.rules, name)
	delete(ae.activeAlerts, name)
}

// GetRules returns all rules
func (ae *AlertEngine) GetRules() []*AlertRule {
	ae.mu.RLock()
	defer ae.mu.RUnlock()

	rules := make([]*AlertRule, 0, len(ae.rules))
	for _, rule := range ae.rules {
		rules = append(rules, rule)
	}
	return rules
}

// GetActiveAlerts returns all firing alerts
func (ae *AlertEngine) GetActiveAlerts() []*Alert {
	ae.mu.RLock()
	defer ae.mu.RUnlock()

	alerts := make([]*Alert, 0, len(ae.activeAlerts))
	for _, alert := range ae.activeAlerts {
		if alert.State == StateFiring {
			alerts = append(alerts, alert)
		}
	}
	return alerts
}

// AddHandler adds an alert handler
func (ae *AlertEngine) AddHandler(handler AlertHandler) {
	ae.mu.Lock()
	defer ae.mu.Unlock()
	ae.handlers = append(ae.handlers, handler)
}

// Start begins alert evaluation
func (ae *AlertEngine) Start() {
	ticker := time.NewTicker(ae.evaluationInterval)
	go func() {
		for {
			select {
			case <-ticker.C:
				ae.evaluate()
			case <-ae.stopChan:
				ticker.Stop()
				return
			}
		}
	}()
	fmt.Printf("Alert engine started (evaluation interval: %v)\n", ae.evaluationInterval)
}

// Stop stops alert evaluation
func (ae *AlertEngine) Stop() {
	close(ae.stopChan)
}

// evaluate evaluates all rules
func (ae *AlertEngine) evaluate() {
	ae.mu.RLock()
	rules := make([]*AlertRule, 0, len(ae.rules))
	for _, rule := range ae.rules {
		rules = append(rules, rule)
	}
	ae.mu.RUnlock()

	for _, rule := range rules {
		ae.evaluateRule(rule)
	}
}

// evaluateRule evaluates a single rule
func (ae *AlertEngine) evaluateRule(rule *AlertRule) {
	now := time.Now()

	// Query data for the duration period
	end := now.UnixMilli()
	start := now.Add(-rule.Duration).UnixMilli()

	results, err := ae.queryEngine.Execute(rule.Query, start, end)
	if err != nil {
		fmt.Printf("Error evaluating rule %s: %v\n", rule.Name, err)
		return
	}

	// Check if condition is met
	conditionMet := false
	var value float64

	if len(results) > 0 {
		// Use the latest value from the first result
		for _, result := range results {
			if len(result.Values) > 0 {
				latestSample := result.Values[len(result.Values)-1]
				value = latestSample.Value
				conditionMet = ae.compareValue(value, rule.Operator, rule.Threshold)
				break
			}
		}
	}

	ae.mu.Lock()
	defer ae.mu.Unlock()

	existingAlert, exists := ae.activeAlerts[rule.Name]

	if conditionMet {
		if !exists {
			// New alert
			alert := &Alert{
				Rule:        rule,
				State:       StatePending,
				ActiveSince: now,
				Value:       value,
				Labels:      rule.Labels,
			}
			ae.activeAlerts[rule.Name] = alert
		} else if existingAlert.State == StatePending {
			// Check if it's been pending long enough
			if now.Sub(existingAlert.ActiveSince) >= rule.Duration {
				existingAlert.State = StateFiring
				existingAlert.Value = value
				ae.notifyHandlers(existingAlert)
				fmt.Printf("🚨 ALERT FIRING: %s (value: %.2f, threshold: %.2f)\n",
					rule.Name, value, rule.Threshold)
			}
		} else if existingAlert.State == StateFiring {
			// Update value
			existingAlert.Value = value
		}
	} else {
		// Condition not met
		if exists && existingAlert.State == StateFiring {
			// Resolve alert
			existingAlert.State = StateResolved
			ae.notifyHandlers(existingAlert)
			fmt.Printf("✅ ALERT RESOLVED: %s\n", rule.Name)
			delete(ae.activeAlerts, rule.Name)
		} else if exists && existingAlert.State == StatePending {
			// Remove pending alert
			delete(ae.activeAlerts, rule.Name)
		}
	}
}

// compareValue compares a value against a threshold
func (ae *AlertEngine) compareValue(value float64, op ComparisonOperator, threshold float64) bool {
	switch op {
	case OpGreaterThan:
		return value > threshold
	case OpLessThan:
		return value < threshold
	case OpEquals:
		return value == threshold
	case OpGreaterOrEqual:
		return value >= threshold
	case OpLessOrEqual:
		return value <= threshold
	default:
		return false
	}
}

// notifyHandlers calls all registered handlers
func (ae *AlertEngine) notifyHandlers(alert *Alert) {
	for _, handler := range ae.handlers {
		go handler(alert)
	}
}
