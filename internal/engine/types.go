package engine

// ── Config types (mirrors rules.yaml) ─────────────────────────────────────────

type Config struct {
	GapRules         []GapRule         `yaml:"gap_rules"`
	EligibilityRules []EligibilityGroup `yaml:"eligibility_rules"`
}

type GapRule struct {
	ID                 string  `yaml:"id"`
	Field              string  `yaml:"field"`
	Operator           string  `yaml:"operator"`
	Value              float64 `yaml:"value"`
	Impact             string  `yaml:"impact"`
	EstimatedScoreGain int     `yaml:"estimated_score_gain"`
	Weight             float64 `yaml:"weight"`
	ActionTemplate     string  `yaml:"action_template"`
}

type EligibilityGroup struct {
	Name  string           `yaml:"name"`
	Logic string           `yaml:"logic"` // "AND" or "OR"
	Rules []EligibilityRule `yaml:"rules"`
}

type EligibilityRule struct {
	ID              string   `yaml:"id"`
	Field           string   `yaml:"field"`
	Operator        string   `yaml:"operator"`
	Value           float64  `yaml:"value"`
	Min             float64  `yaml:"min"`
	Max             float64  `yaml:"max"`
	Values          []string `yaml:"values"`
	MultiplierField string   `yaml:"multiplier_field"`
	Multiplier      float64  `yaml:"multiplier"`
	Weight          float64  `yaml:"weight"`
	Message         string   `yaml:"message"`
}

// ── Input types ────────────────────────────────────────────────────────────────

// CreditReport is the input for gap_analysis mode.
// All fields are float64 so missing fields can be detected (pointer = nil).
type CreditReport map[string]interface{}

// CustomerProfile is the input for eligibility mode.
type CustomerProfile map[string]interface{}

// ── Output types ───────────────────────────────────────────────────────────────

type GapResult struct {
	ID                 string `json:"id"`
	Impact             string `json:"impact"`
	EstimatedScoreGain int    `json:"estimated_score_gain"`
	Action             string `json:"action"`
}

type GapAnalysisOutput struct {
	CustomerID            string      `json:"customer_id"`
	Mode                  string      `json:"mode"`
	GapsFound             int         `json:"gaps_found"`
	TotalPotentialScoreGain int       `json:"total_potential_score_gain"`
	Gaps                  []GapResult `json:"gaps"`
}

type RuleResult struct {
	Rule   string `json:"rule"`
	Passed bool   `json:"passed"`
	Reason string `json:"reason,omitempty"`
}

type EligibilityOutput struct {
	CustomerID  string       `json:"customer_id"`
	Mode        string       `json:"mode"`
	Eligible    bool         `json:"eligible"`
	Rules       []RuleResult `json:"rules"`
	FailReasons []string     `json:"fail_reasons"`
	NextStep    string       `json:"next_step"`
	RiskScore   float64      `json:"risk_score"` // bonus
}
