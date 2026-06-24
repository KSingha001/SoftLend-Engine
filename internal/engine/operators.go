package engine

import (
	"fmt"
	"strings"
)

// EvalOperator evaluates a single rule operator against a field value.
// rule is the EligibilityRule (carries value/min/max/values/multiplier_field).
// data is the full input map so lte_multiplier can look up a second field.
func EvalOperator(op string, fieldVal interface{}, rule EligibilityRule, data map[string]interface{}) (bool, error) {
	switch op {
	case "gte":
		n, err := toFloat(fieldVal)
		if err != nil {
			return false, err
		}
		return n >= rule.Value, nil

	case "lte":
		n, err := toFloat(fieldVal)
		if err != nil {
			return false, err
		}
		return n <= rule.Value, nil

	case "gt":
		n, err := toFloat(fieldVal)
		if err != nil {
			return false, err
		}
		return n > rule.Value, nil

	case "lt":
		n, err := toFloat(fieldVal)
		if err != nil {
			return false, err
		}
		return n < rule.Value, nil

	case "eq":
		n, err := toFloat(fieldVal)
		if err != nil {
			return false, err
		}
		return n == rule.Value, nil

	case "between":
		n, err := toFloat(fieldVal)
		if err != nil {
			return false, err
		}
		return n >= rule.Min && n <= rule.Max, nil

	case "in":
		s, ok := fieldVal.(string)
		if !ok {
			return false, fmt.Errorf("field value must be a string for 'in' operator, got %T", fieldVal)
		}
		for _, v := range rule.Values {
			if strings.EqualFold(s, v) {
				return true, nil
			}
		}
		return false, nil

	case "lte_multiplier":
		n, err := toFloat(fieldVal)
		if err != nil {
			return false, err
		}
		multiplierVal, ok := data[rule.MultiplierField]
		if !ok {
			return false, fmt.Errorf("missing field %q required by lte_multiplier", rule.MultiplierField)
		}
		m, err := toFloat(multiplierVal)
		if err != nil {
			return false, err
		}
		return n <= m*rule.Multiplier, nil

	default:
		return false, fmt.Errorf("unknown operator %q", op)
	}
}

// EvalGapOperator is a simpler version for gap rules (no between/in/lte_multiplier).
func EvalGapOperator(op string, fieldVal, threshold float64) (bool, error) {
	switch op {
	case "gt":
		return fieldVal > threshold, nil
	case "lt":
		return fieldVal < threshold, nil
	case "gte":
		return fieldVal >= threshold, nil
	case "lte":
		return fieldVal <= threshold, nil
	case "eq":
		return fieldVal == threshold, nil
	default:
		return false, fmt.Errorf("unknown gap operator %q", op)
	}
}

// toFloat converts interface{} to float64.
func toFloat(v interface{}) (float64, error) {
	switch val := v.(type) {
	case float64:
		return val, nil
	case float32:
		return float64(val), nil
	case int:
		return float64(val), nil
	case int64:
		return float64(val), nil
	case int32:
		return float64(val), nil
	default:
		return 0, fmt.Errorf("cannot convert %T to float64", v)
	}
}
