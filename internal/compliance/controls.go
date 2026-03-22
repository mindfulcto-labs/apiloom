// Package compliance provides a generic compliance control framework
// with automated evidence collection and readiness scoring.
package compliance

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// ControlStatus represents the result of evaluating a compliance control.
type ControlStatus int

const (
	// StatusPass indicates the control requirement is fully met.
	StatusPass ControlStatus = iota
	// StatusFail indicates the control requirement is not met.
	StatusFail
	// StatusPartial indicates partial compliance.
	StatusPartial
	// StatusNotApplicable indicates the control does not apply.
	StatusNotApplicable
)

// String returns the string representation of a ControlStatus.
func (s ControlStatus) String() string {
	switch s {
	case StatusPass:
		return "pass"
	case StatusFail:
		return "fail"
	case StatusPartial:
		return "partial"
	case StatusNotApplicable:
		return "not_applicable"
	default:
		return "unknown"
	}
}

// MarshalJSON encodes a ControlStatus as its string representation.
func (s ControlStatus) MarshalJSON() ([]byte, error) {
	return []byte(`"` + s.String() + `"`), nil
}

// UnmarshalJSON decodes a ControlStatus from its string representation.
func (s *ControlStatus) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}
	switch str {
	case "pass":
		*s = StatusPass
	case "fail":
		*s = StatusFail
	case "partial":
		*s = StatusPartial
	case "not_applicable":
		*s = StatusNotApplicable
	default:
		return fmt.Errorf("unknown control status: %s", str)
	}
	return nil
}

// Evidence represents collected proof that a control is satisfied.
type Evidence struct {
	Timestamp   time.Time `json:"timestamp"`
	Source      string    `json:"source"`
	Description string    `json:"description"`
	Automated   bool      `json:"automated"`
}

// Control defines a single compliance control with an evaluation function.
type Control struct {
	ID          string
	Category    string
	Name        string
	Description string
	Evaluate    func(ctx context.Context) (ControlStatus, []Evidence, error)
}

// ControlSet holds a collection of controls to evaluate together.
type ControlSet struct {
	Controls []Control
}

// ControlResult captures the outcome of evaluating a single control.
type ControlResult struct {
	ControlID string        `json:"control_id"`
	Category  string        `json:"category"`
	Name      string        `json:"name"`
	Status    ControlStatus `json:"status"`
	Evidence  []Evidence    `json:"evidence,omitempty"`
	Error     error         `json:"-"`
}

// ControlReport is the aggregate result of evaluating a ControlSet.
type ControlReport struct {
	Results        []ControlResult `json:"results"`
	ReadinessScore int             `json:"readiness_score"`
	EvaluatedAt    time.Time       `json:"evaluated_at"`
}

// EvaluateControls runs all controls in a set and returns an aggregate report.
// Readiness score is calculated as (pass count / applicable count * 100).
// Controls that return errors are treated as failures.
func EvaluateControls(ctx context.Context, set ControlSet) (ControlReport, error) {
	report := ControlReport{
		Results:     make([]ControlResult, 0, len(set.Controls)),
		EvaluatedAt: time.Now(),
	}

	if len(set.Controls) == 0 {
		return report, nil
	}

	var passCount, applicableCount int

	for _, ctrl := range set.Controls {
		result := ControlResult{
			ControlID: ctrl.ID,
			Category:  ctrl.Category,
			Name:      ctrl.Name,
		}

		status, evidence, err := ctrl.Evaluate(ctx)
		if err != nil {
			result.Status = StatusFail
			result.Error = err
			applicableCount++
		} else {
			result.Status = status
			result.Evidence = evidence

			if status != StatusNotApplicable {
				applicableCount++
				if status == StatusPass {
					passCount++
				}
			}
		}

		report.Results = append(report.Results, result)
	}

	if applicableCount > 0 {
		report.ReadinessScore = (passCount * 100) / applicableCount
	}

	return report, nil
}
