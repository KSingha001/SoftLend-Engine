package engine

import (
	"fmt"
	"sort"
	"strings"
)

// impactOrder assigns a sort rank so high > medium > low.
var impactOrder = map[string]int{"high": 0, "medium": 1, "low": 2}

// AnalyseGaps runs all gap rules against a credit report and returns a ranked list.
func AnalyseGaps(cfg *Config, report map[string]interface{}) (*GapAnalysisOutput, error) {
	customerID, _ := report["customer_id"].(string)

	var gaps []GapResult

	for _, rule := range cfg.GapRules {
		raw, ok := report[rule.Field]
		if !ok {
			return nil, fmt.Errorf("missing required field %q in credit report", rule.Field)
		}

		fieldVal, err := toFloat(raw)
		if err != nil {
			return nil, fmt.Errorf("field %q: %w", rule.Field, err)
		}

		fired, err := EvalGapOperator(rule.Operator, fieldVal, rule.Value)
		if err != nil {
			return nil, fmt.Errorf("rule %q: %w", rule.ID, err)
		}

		if fired {
			action := strings.ReplaceAll(rule.ActionTemplate, "{current_value}", fmt.Sprintf("%v", formatVal(fieldVal)))
			gaps = append(gaps, GapResult{
				ID:                 rule.ID,
				Impact:             rule.Impact,
				EstimatedScoreGain: rule.EstimatedScoreGain,
				Action:             action,
			})
		}
	}

	// Sort: impact rank ascending, then score gain descending within same impact.
	sort.SliceStable(gaps, func(i, j int) bool {
		ri := impactOrder[gaps[i].Impact]
		rj := impactOrder[gaps[j].Impact]
		if ri != rj {
			return ri < rj
		}
		return gaps[i].EstimatedScoreGain > gaps[j].EstimatedScoreGain
	})

	total := 0
	for _, g := range gaps {
		total += g.EstimatedScoreGain
	}

	return &GapAnalysisOutput{
		CustomerID:              customerID,
		Mode:                    "gap_analysis",
		GapsFound:               len(gaps),
		TotalPotentialScoreGain: total,
		Gaps:                    gaps,
	}, nil
}

// formatVal removes trailing ".0" for whole numbers so "87.0" becomes "87".
func formatVal(f float64) interface{} {
	if f == float64(int(f)) {
		return int(f)
	}
	return f
}
