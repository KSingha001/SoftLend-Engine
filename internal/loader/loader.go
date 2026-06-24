package loader

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/softlend/engine/internal/engine"
	"gopkg.in/yaml.v3"
)

// LoadConfig reads and parses rules.yaml.
func LoadConfig(path string) (*engine.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read config %q: %w", path, err)
	}
	var cfg engine.Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("cannot parse config %q: %w", path, err)
	}
	return &cfg, nil
}

// LoadJSON reads a JSON file into a generic map.
func LoadJSON(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read input %q: %w", path, err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("cannot parse JSON %q: %w", path, err)
	}
	return result, nil
}
