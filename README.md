# Softlend Rule Engine

A config-driven, two-stage credit analysis engine built in Go.

**Stage 1 — Gap analysis:** given a credit report, identify which rules fire and produce a ranked list of improvement actions.

**Stage 2 — Eligibility evaluation:** given a customer profile, evaluate loan eligibility and return pass/fail per rule with reasons.

All thresholds live in `rules.yaml`. Adding or changing a rule requires zero code changes.

---

## Setup

### Prerequisites

- Go 1.22+

### Install and build

```bash
git clone <your-repo-url>
cd softlend-engine
go build ./...
```

No external network calls needed — dependencies are vendored in `vendor/`.

---

## Running each mode

### Gap analysis

```bash
go run engine.go --mode gap_analysis --input testdata/report.json
```

### Eligibility evaluation

```bash
go run engine.go --mode eligibility --input testdata/profile.json
```

### Custom config path

```bash
go run engine.go --mode gap_analysis --input my_report.json --config rules.yaml
```

### Full flag reference

| Flag | Default | Description |
|---|---|---|
| `--mode` | required | `gap_analysis` or `eligibility` |
| `--input` | required | path to input JSON file |
| `--config` | `rules.yaml` | path to rules YAML file |

---

## Running tests

```bash
go test -v ./...
```

Expected output: 9 tests, all PASS.

---

## Bonus: HTTP server

The engine also exposes a `POST /analyse` endpoint. To start it, add `--serve` to your main or run directly:

```bash
go run engine.go --serve --port 8080
```

Then send requests:

```bash
curl -X POST http://localhost:8080/analyse \
  -H "Content-Type: application/json" \
  -d '{"mode":"gap_analysis","customer_id":"C001","credit_utilisation_pct":87,"missed_payments_12m":2,"written_off_accounts":0,"credit_age_months":14,"hard_enquiries_6m":2}'
```

---

## How to add a new rule

### New gap rule

Open `rules.yaml` and add an entry under `gap_rules`. No code changes needed.

```yaml
gap_rules:
  - id: my_new_rule
    field: some_field_name      # must match the key in the input JSON
    operator: gt                # see operators table below
    value: 50
    impact: high                # high | medium | low
    estimated_score_gain: 20
    weight: 0.15
    action_template: "Fix {current_value} to improve your score"
```

### New eligibility rule

Add under the `rules` list inside any `eligibility_rules` group:

```yaml
eligibility_rules:
  - name: standard_eligibility
    logic: AND
    rules:
      - id: my_check
        field: some_field
        operator: gte
        value: 100
        weight: 0.10
        message: "some_field must be at least 100"
```

---

## Operators

| Operator | Meaning | Example |
|---|---|---|
| `gte` | field >= value | `cibil_score >= 650` |
| `lte` | field <= value | `foir <= 0.5` |
| `gt` | field > value | `credit_utilisation_pct > 30` |
| `lt` | field < value | `credit_age_months < 36` |
| `eq` | field == value | `written_off_accounts == 0` |
| `between` | min <= field <= max | `21 <= age <= 60` |
| `in` | field in values list | `employment_type in [salaried, self_employed]` |
| `lte_multiplier` | field <= other_field × multiplier | `requested_amount <= monthly_income × 10` |

---

## Code structure

```
softlend-engine/
├── engine.go                    CLI entry point
├── engine_test.go               9 test cases covering both modes
├── rules.yaml                   ALL rules and thresholds — only file you edit
├── go.mod / go.sum
├── vendor/                      Vendored dependencies (no internet needed)
├── testdata/
│   ├── report.json              Sample credit report (gap analysis input)
│   └── profile.json             Sample customer profile (eligibility input)
├── internal/
│   ├── loader/
│   │   └── loader.go            Reads rules.yaml and input JSON
│   └── engine/
│       ├── types.go             All structs (config, input, output)
│       ├── operators.go         All operator implementations
│       ├── gap.go               Stage 1: gap analysis logic
│       └── eligibility.go       Stage 2: eligibility + AND/OR logic + risk score
└── server/
    └── server.go                Bonus: HTTP POST /analyse endpoint
```

### Design decisions

`operators.go` is the only place that knows how to evaluate a condition. Adding a new operator (e.g. `not_in`) means adding one `case` there — not touching the gap or eligibility logic.

`types.go` mirrors `rules.yaml` exactly so YAML unmarshalling is straightforward and any schema mismatch is caught at startup.

The engine never reads a threshold from Go code — every number comes from YAML.

---

## Bonus features

**Weighted risk score** — each eligibility rule has a `weight` (0–1). The output includes:

```
risk_score = (sum of weights of failed rules / sum of all weights) × 100
```

**HTTP endpoint** — `POST /analyse` accepts the full input + mode in one JSON body and returns the engine output.
