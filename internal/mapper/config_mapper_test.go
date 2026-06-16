package mapper

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chaosforge/fhir-contract-generator/internal/config"
)

func TestInitMapperConfig(t *testing.T) {
	cfg := config.MapperConfig{
		ConfidenceThreshold: 0.75,
		ChainDepth:          5,
		TimeoutSeconds:      60,
	}
	InitMapperConfig(cfg)

	got := GetMapperConfig()
	if got.ConfidenceThreshold != 0.75 {
		t.Errorf("ConfidenceThreshold = %.2f, want 0.75", got.ConfidenceThreshold)
	}
	if got.ChainDepth != 5 {
		t.Errorf("ChainDepth = %d, want 5", got.ChainDepth)
	}
	if got.TimeoutSeconds != 60 {
		t.Errorf("TimeoutSeconds = %d, want 60", got.TimeoutSeconds)
	}
}

func TestGetConfidenceThreshold(t *testing.T) {
	cfg := config.MapperConfig{ConfidenceThreshold: 0.8, ChainDepth: 3, TimeoutSeconds: 30}
	InitMapperConfig(cfg)

	if got := GetConfidenceThreshold(); got != 0.8 {
		t.Errorf("GetConfidenceThreshold() = %.2f, want 0.8", got)
	}
}

func TestGetChainDepth(t *testing.T) {
	cfg := config.MapperConfig{ConfidenceThreshold: 0.7, ChainDepth: 4, TimeoutSeconds: 30}
	InitMapperConfig(cfg)

	if got := GetChainDepth(); got != 4 {
		t.Errorf("GetChainDepth() = %d, want 4", got)
	}
}

func TestGetTimeoutSeconds(t *testing.T) {
	cfg := config.MapperConfig{ConfidenceThreshold: 0.7, ChainDepth: 3, TimeoutSeconds: 45}
	InitMapperConfig(cfg)

	if got := GetTimeoutSeconds(); got != 45 {
		t.Errorf("GetTimeoutSeconds() = %d, want 45", got)
	}
}

func TestIsLowConfidence(t *testing.T) {
	// threshold=0.7 → normalized: High=1.0(≥0.7), Medium=0.67(<0.7), Low=0.33(<0.7), None=0.0(<0.7)
	cfg := config.MapperConfig{ConfidenceThreshold: 0.7, ChainDepth: 3, TimeoutSeconds: 30}
	InitMapperConfig(cfg)

	tests := []struct {
		score    ConfidenceScore
		expected bool
	}{
		{ConfidenceHigh, false},
		{ConfidenceMedium, true},
		{ConfidenceLow, true},
		{ConfidenceNone, true},
	}

	for _, tc := range tests {
		got := IsLowConfidence(tc.score)
		if got != tc.expected {
			t.Errorf("IsLowConfidence(%v) = %v, want %v", tc.score, got, tc.expected)
		}
	}
}

func TestValidateMapperConfig_Valid(t *testing.T) {
	cfg := config.MapperConfig{ConfidenceThreshold: 0.75, ChainDepth: 5, TimeoutSeconds: 60}
	InitMapperConfig(cfg)

	if err := ValidateMapperConfig(); err != nil {
		t.Errorf("ValidateMapperConfig() error = %v, want nil", err)
	}
}

func TestValidateMapperConfig_ThresholdOutOfRange(t *testing.T) {
	cfg := config.MapperConfig{ConfidenceThreshold: 1.5, ChainDepth: 5, TimeoutSeconds: 60}
	InitMapperConfig(cfg)

	if err := ValidateMapperConfig(); err == nil {
		t.Error("ValidateMapperConfig() error = nil, want error for threshold > 1.0")
	}
}

func TestValidateMapperConfig_ThresholdNegative(t *testing.T) {
	cfg := config.MapperConfig{ConfidenceThreshold: -0.1, ChainDepth: 5, TimeoutSeconds: 60}
	InitMapperConfig(cfg)

	if err := ValidateMapperConfig(); err == nil {
		t.Error("ValidateMapperConfig() error = nil, want error for negative threshold")
	}
}

func TestValidateMapperConfig_ChainDepthOutOfRange(t *testing.T) {
	cfg := config.MapperConfig{ConfidenceThreshold: 0.7, ChainDepth: 15, TimeoutSeconds: 60}
	InitMapperConfig(cfg)

	if err := ValidateMapperConfig(); err == nil {
		t.Error("ValidateMapperConfig() error = nil, want error for chain_depth > 10")
	}
}

func TestValidateMapperConfig_TimeoutOutOfRange(t *testing.T) {
	cfg := config.MapperConfig{ConfidenceThreshold: 0.7, ChainDepth: 3, TimeoutSeconds: 500}
	InitMapperConfig(cfg)

	if err := ValidateMapperConfig(); err == nil {
		t.Error("ValidateMapperConfig() error = nil, want error for timeout > 300")
	}
}

func TestReloadMapperConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.yaml")
	configContent := `FHIR_VERSION: R4
mapper:
  confidence_threshold: 0.6
  chain_depth: 4
  timeout_seconds: 45
llm:
  api_key: ""
  model: gpt-4o
`
	if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}

	SetConfigPath(configPath)

	// Initialize first
	InitMapperConfig(config.MapperConfig{ConfidenceThreshold: 0.7, ChainDepth: 3, TimeoutSeconds: 30})

	// Reload
	if err := ReloadMapperConfig(); err != nil {
		t.Fatalf("ReloadMapperConfig() error = %v, want nil", err)
	}

	got := GetMapperConfig()
	if got.ConfidenceThreshold != 0.6 {
		t.Errorf("After reload: ConfidenceThreshold = %.2f, want 0.6", got.ConfidenceThreshold)
	}
	if got.ChainDepth != 4 {
		t.Errorf("After reload: ChainDepth = %d, want 4", got.ChainDepth)
	}
	if got.TimeoutSeconds != 45 {
		t.Errorf("After reload: TimeoutSeconds = %d, want 45", got.TimeoutSeconds)
	}
}

func TestReloadMapperConfig_InvalidYAML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "invalid.yaml")
	// Write malformed YAML
	if err := os.WriteFile(configPath, []byte("FHIR_VERSION: [invalid yaml content"), 0644); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}

	SetConfigPath(configPath)

	// Initialize first with valid config
	InitMapperConfig(config.MapperConfig{ConfidenceThreshold: 0.7, ChainDepth: 3, TimeoutSeconds: 30})

	// Reload from malformed YAML should return error
	if err := ReloadMapperConfig(); err == nil {
		t.Error("ReloadMapperConfig() with invalid YAML should return error")
	}

	// Config should remain unchanged
	got := GetMapperConfig()
	if got.ConfidenceThreshold != 0.7 {
		t.Errorf("Config should remain unchanged after failed reload: ConfidenceThreshold = %.2f, want 0.7", got.ConfidenceThreshold)
	}
}
