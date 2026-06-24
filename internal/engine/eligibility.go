package engine

import (
	"fmt"
	"strings"
)

// EvaluateEligibility runs the eligibility rule groups against a customer profile.
func EvaluateEligibility(cfg *Config, profile map[string]interface{}) (*EligibilityOutput, error) {
	customerID, _ := profile["customer_id"].(string)

	// Use the first group (standard_eligibility). Multiple groups could be added to YAML easily.
	if len(cfg.EligibilityRules) == 0 {
		return nil, fmt.Errorf("no eligibility_rules defined in config")
	}
	group := cfg.EligibilityRules[0]

	var results []RuleResult
	var failReasons []string
	var totalWeight, failedWeight float64

	for _, rule := range group.Rules {
		raw, ok := profile[rule.Field]
		if !ok {
			return nil, fmt.Errorf("missing required field %q in customer profile", rule.Field)
		}

		passed, err := EvalOperator(rule.Operator, raw, rule, profile)
		if err != nil {
			return nil, fmt.Errorf("rule %q: %w", rule.ID, err)
		}

		result := RuleResult{Rule: rule.ID, Passed: passed}
		if !passed {
			result.Reason = buildFailReason(rule, raw, profile)
			failReasons = append(failReasons, rule.ID)
			failedWeight += rule.Weight
		}

		totalWeight += rule.Weight
		results = append(results, result)
	}

	// Determine eligibility based on group logic.
	var eligible bool
	switch strings.ToUpper(group.Logic) {
	case "AND":
		eligible = len(failReasons) == 0
	case "OR":
		eligible = len(failReasons) < len(group.Rules)
	default:
		return nil, fmt.Errorf("unknown group logic %q", group.Logic)
	}

	// Bonus: risk_score = (failed weights / total weights) × 100
	riskScore := 0.0
	if totalWeight > 0 {
		riskScore = (failedWeight / totalWeight) * 100
	}

	nextStep := "You are eligible! Proceed to view loan offers."
	if !eligible {
		nextStep = buildNextStep(failReasons, cfg)
	}

	return &EligibilityOutput{
		CustomerID:  customerID,
		Mode:        "eligibility",
		Eligible:    eligible,
		Rules:       results,
		FailReasons: failReasons,
		NextStep:    nextStep,
		RiskScore:   riskScore,
	}, nil
}

func buildFailReason(rule EligibilityRule, raw interface{}, profile map[string]interface{}) string {
	switch rule.Operator {
	case "gte":
		return fmt.Sprintf("%v %v is below required %v", rule.Field, raw, rule.Value)
	case "lte":
		return fmt.Sprintf("%v %v exceeds maximum %v", rule.Field, raw, rule.Value)
	case "between":
		return fmt.Sprintf("%v %v is outside range [%v, %v]", rule.Field, raw, rule.Min, rule.Max)
	case "in":
		return fmt.Sprintf("%v %q is not in allowed values %v", rule.Field, raw, rule.Values)
	case "eq":
		return fmt.Sprintf("%v %v must equal %v", rule.Field, raw, rule.Value)
	case "lte_multiplier":
		mVal, _ := profile[rule.MultiplierField]
		cap, _ := toFloat(mVal)
		return fmt.Sprintf("%v %v exceeds %v× %v (max %.0f)", rule.Field, raw, rule.Multiplier, rule.MultiplierField, cap*rule.Multiplier)
	}
	return rule.Message
}

func buildNextStep(failReasons []string, cfg *Config) string {
	if len(failReasons) == 0 {
		return ""
	}
	// Check if cibil_score is a fail — give targeted advice.
	for _, id := range failReasons {
		if id == "cibil_score" {
			return "Improve your CIBIL score. See gap analysis output for a personalised improvement plan."
		}
	}
	return fmt.Sprintf("Address the following issues to become eligible: %s", strings.Join(failReasons, ", "))
}
