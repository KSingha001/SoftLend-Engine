package server

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/softlend/engine/internal/engine"
	"github.com/softlend/engine/internal/loader"
)

type analyseRequest struct {
	Mode string `json:"mode"`
	// All other fields go into the input map directly.
}

// StartServer starts the HTTP server on the given address.
func StartServer(addr, configPath string) error {
	cfg, err := loader.LoadConfig(configPath)
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	http.HandleFunc("/analyse", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "only POST is supported")
			return
		}

		var body map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
			return
		}

		mode, _ := body["mode"].(string)
		if mode == "" {
			writeError(w, http.StatusBadRequest, `"mode" field is required: gap_analysis | eligibility`)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		var result interface{}
		switch mode {
		case "gap_analysis":
			result, err = engine.AnalyseGaps(cfg, body)
		case "eligibility":
			result, err = engine.EvaluateEligibility(cfg, body)
		default:
			writeError(w, http.StatusBadRequest, fmt.Sprintf("unknown mode %q", mode))
			return
		}

		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}

		w.WriteHeader(http.StatusOK)
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.Encode(result)
	})

	fmt.Printf("Softlend engine HTTP server listening on %s\n", addr)
	return http.ListenAndServe(addr, nil)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
