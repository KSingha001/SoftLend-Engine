package main

import (
	"testing"

	"github.com/softlend/engine/internal/engine"
	"github.com/softlend/engine/internal/loader"
)

// loadTestConfig is a helper so every test uses the real rules.yaml.
func loadTestConfig(t *testing.T) *engine.Config {
	t.Helper()
	cfg, err := loader.LoadConfig("rules.yaml")
	if err != nil {
		t.Fatalf("could not load rules.yaml: %v", err)
	}
	return cfg
}

// ── Gap analysis tests ─────────────────────────────────────────────────────────

// TC1: All 5 gap rules should fire when all fields breach their thresholds.
func TestGapAnalysis_AllRulesFire(t *testing.T) {
	cfg := loadTestConfig(t)
	report := map[string]interface{}{
		"customer_id":             "C001",
		"credit_utilisation_pct": float64(87),
		"missed_payments_12m":    float64(2),
		"written_off_accounts":   float64(1),
		"credit_age_months":      float64(14),
		"hard_enquiries_6m":      float64(5),
	}
	out, err := engine.AnalyseGaps(cfg, report)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.GapsFound != 5 {
		t.Errorf("expected 5 gaps, got %d", out.GapsFound)
	}
}

// TC2: No gaps found when the customer's report is clean.
func TestGapAnalysis_NoGaps(t *testing.T) {
	cfg := loadTestConfig(t)
	report := map[string]interface{}{
		"customer_id":             "C002",
		"credit_utilisation_pct": float64(20),
		"missed_payments_12m":    float64(0),
		"written_off_accounts":   float64(0),
		"credit_age_months":      float64(48),
		"hard_enquiries_6m":      float64(1),
	}
	out, err := engine.AnalyseGaps(cfg, report)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.GapsFound != 0 {
		t.Errorf("expected 0 gaps, got %d", out.GapsFound)
	}
	if len(out.Gaps) != 0 {
		t.Errorf("expected empty gaps slice, got %v", out.Gaps)
	}
}

// TC3: {current_value} in action_template is replaced with the actual field value.
func TestGapAnalysis_ActionTemplateSubstitution(t *testing.T) {
	cfg := loadTestConfig(t)
	report := map[string]interface{}{
		"customer_id":             "C003",
		"credit_utilisation_pct": float64(87),
		"missed_payments_12m":    float64(0),
		"written_off_accounts":   float64(0),
		"credit_age_months":      float64(48),
		"hard_enquiries_6m":      float64(0),
	}
	out, err := engine.AnalyseGaps(cfg, report)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.GapsFound != 1 {
		t.Fatalf("expected 1 gap, got %d", out.GapsFound)
	}
	action := out.Gaps[0].Action
	// Should contain "87" (the substituted value), NOT "{current_value}"
	if action == "" {
		t.Error("action is empty")
	}
	for _, bad := range []string{"{current_value}", "{currentvalue}"} {
		if contains(action, bad) {
			t.Errorf("action template was not substituted — found %q in %q", bad, action)
		}
	}
	if !contains(action, "87") {
		t.Errorf("expected '87' in action, got: %q", action)
	}
}

// TC4: Gaps are sorted high → medium → low, and score gain descending within the same impact.
func TestGapAnalysis_SortOrder(t *testing.T) {
	cfg := loadTestConfig(t)
	report := map[string]interface{}{
		"customer_id":             "C004",
		"credit_utilisation_pct": float64(87), // high, +35
		"missed_payments_12m":    float64(2),  // high, +25
		"written_off_accounts":   float64(0),  // should not fire
		"credit_age_months":      float64(14), // medium, +10
		"hard_enquiries_6m":      float64(5),  // medium, +10
	}
	out, err := engine.AnalyseGaps(cfg, report)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.GapsFound < 2 {
		t.Fatalf("expected at least 2 gaps, got %d", out.GapsFound)
	}
	// First gap must be high impact.
	if out.Gaps[0].Impact != "high" {
		t.Errorf("first gap should be high impact, got %q", out.Gaps[0].Impact)
	}
	// Within high-impact gaps, higher score gain comes first.
	highGaps := []engine.GapResult{}
	for _, g := range out.Gaps {
		if g.Impact == "high" {
			highGaps = append(highGaps, g)
		}
	}
	for i := 1; i < len(highGaps); i++ {
		if highGaps[i].EstimatedScoreGain > highGaps[i-1].EstimatedScoreGain {
			t.Errorf("high-impact gaps not sorted by score gain desc: %d before %d",
				highGaps[i-1].EstimatedScoreGain, highGaps[i].EstimatedScoreGain)
		}
	}
}

// TC5: Missing field in gap analysis input returns a clear error, not a panic.
func TestGapAnalysis_MissingField(t *testing.T) {
	cfg := loadTestConfig(t)
	// Deliberately omit credit_utilisation_pct.
	report := map[string]interface{}{
		"customer_id":          "C005",
		"missed_payments_12m":  float64(0),
		"written_off_accounts": float64(0),
		"credit_age_months":    float64(48),
		"hard_enquiries_6m":    float64(1),
	}
	_, err := engine.AnalyseGaps(cfg, report)
	if err == nil {
		t.Fatal("expected an error for missing field, got nil")
	}
}

// ── Eligibility tests ──────────────────────────────────────────────────────────

// TC6: All eligibility rules pass → eligible: true, fail_reasons empty.
func TestEligibility_AllPass(t *testing.T) {
	cfg := loadTestConfig(t)
	profile := map[string]interface{}{
		"customer_id":          "C006",
		"age":                  float64(30),
		"cibil_score":          float64(720),
		"monthly_income":       float64(80000),
		"existing_emis":        float64(10000),
		"foir":                 float64(0.125),
		"employment_type":      "salaried",
		"written_off_accounts": float64(0),
		"requested_amount":     float64(300000),
	}
	out, err := engine.EvaluateEligibility(cfg, profile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !out.Eligible {
		t.Errorf("expected eligible: true, got false. Fail reasons: %v", out.FailReasons)
	}
	if len(out.FailReasons) != 0 {
		t.Errorf("expected no fail_reasons, got %v", out.FailReasons)
	}
	if out.RiskScore != 0 {
		t.Errorf("expected risk_score 0, got %.2f", out.RiskScore)
	}
}

// TC7: Multiple eligibility rules fail — all failures listed in fail_reasons.
func TestEligibility_MultipleFailures(t *testing.T) {
	cfg := loadTestConfig(t)
	profile := map[string]interface{}{
		"customer_id":          "C007",
		"age":                  float64(19),    // fails: below 21
		"cibil_score":          float64(500),   // fails: below 650
		"monthly_income":       float64(60000),
		"existing_emis":        float64(40000),
		"foir":                 float64(0.67),  // fails: above 0.5
		"employment_type":      "salaried",
		"written_off_accounts": float64(0),
		"requested_amount":     float64(200000),
	}
	out, err := engine.EvaluateEligibility(cfg, profile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Eligible {
		t.Error("expected eligible: false, got true")
	}
	expectedFails := map[string]bool{"age": true, "cibil_score": true, "foir": true}
	for _, reason := range out.FailReasons {
		if !expectedFails[reason] {
			t.Errorf("unexpected fail reason %q", reason)
		}
		delete(expectedFails, reason)
	}
	for missing := range expectedFails {
		t.Errorf("expected fail reason %q not found in output", missing)
	}
}

// TC8: Missing field in eligibility input returns a clear error.
func TestEligibility_MissingField(t *testing.T) {
	cfg := loadTestConfig(t)
	// Omit cibil_score deliberately.
	profile := map[string]interface{}{
		"customer_id":          "C008",
		"age":                  float64(30),
		"monthly_income":       float64(60000),
		"foir":                 float64(0.25),
		"employment_type":      "salaried",
		"written_off_accounts": float64(0),
		"requested_amount":     float64(200000),
	}
	_, err := engine.EvaluateEligibility(cfg, profile)
	if err == nil {
		t.Fatal("expected an error for missing field, got nil")
	}
}

// TC9: Bonus — risk_score is non-zero and ≤100 when rules fail.
func TestEligibility_RiskScore(t *testing.T) {
	cfg := loadTestConfig(t)
	profile := map[string]interface{}{
		"customer_id":          "C009",
		"age":                  float64(29),
		"cibil_score":          float64(620), // fails
		"monthly_income":       float64(60000),
		"existing_emis":        float64(15000),
		"foir":                 float64(0.25),
		"employment_type":      "salaried",
		"written_off_accounts": float64(0),
		"requested_amount":     float64(400000),
	}
	out, err := engine.EvaluateEligibility(cfg, profile)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.RiskScore <= 0 {
		t.Errorf("expected risk_score > 0 when rules fail, got %.2f", out.RiskScore)
	}
	if out.RiskScore > 100 {
		t.Errorf("risk_score should be ≤ 100, got %.2f", out.RiskScore)
	}
}

// ── helpers ────────────────────────────────────────────────────────────────────

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		func() bool {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		}())
}
