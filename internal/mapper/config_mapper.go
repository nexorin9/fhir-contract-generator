package mapper

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/chaosforge/fhir-contract-generator/internal/config"
)

// MapperConfig holds the runtime mapper configuration (hot-reloadable).
type MapperConfig struct {
	ConfidenceThreshold float64
	ChainDepth          int
	TimeoutSeconds      int
}

// mapperConfigHolder wraps the MapperConfig with a mutex for thread-safe hot reload.
type mapperConfigHolder struct {
	mu     sync.RWMutex
	config MapperConfig
	loaded bool
}

var (
	configHolder   mapperConfigHolder
	configPath     string
	configReloadCh = make(chan struct{}, 1)
)

// InitMapperConfig initializes the mapper configuration from the given config struct.
// Call this once at startup before using any mapper functions that need thresholds.
func InitMapperConfig(cfg config.MapperConfig) {
	configHolder.mu.Lock()
	defer configHolder.mu.Unlock()
	configHolder.config = MapperConfig{
		ConfidenceThreshold: cfg.ConfidenceThreshold,
		ChainDepth:          cfg.ChainDepth,
		TimeoutSeconds:      cfg.TimeoutSeconds,
	}
	configHolder.loaded = true
}

// InitMapperConfigFromFile loads mapper config directly from a config.yaml file path.
// This enables hot reload without recompilation.
func InitMapperConfigFromFile(path string, cfg *config.Config) error {
	configPath = path
	InitMapperConfig(cfg.Mapper)
	return nil
}

// ReloadMapperConfig reloads the mapper configuration from the config file.
// Called automatically on SIGHUP, or manually via ReloadMapperConfigFromFile.
func ReloadMapperConfig() error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("failed to reload mapper config: %w", err)
	}
	configHolder.mu.Lock()
	defer configHolder.mu.Unlock()
	configHolder.config = MapperConfig{
		ConfidenceThreshold: cfg.Mapper.ConfidenceThreshold,
		ChainDepth:          cfg.Mapper.ChainDepth,
		TimeoutSeconds:      cfg.Mapper.TimeoutSeconds,
	}
	return nil
}

// GetMapperConfig returns the current mapper configuration (thread-safe).
func GetMapperConfig() MapperConfig {
	configHolder.mu.RLock()
	defer configHolder.mu.RUnlock()
	return configHolder.config
}

// GetConfidenceThreshold returns the current confidence threshold.
func GetConfidenceThreshold() float64 {
	return GetMapperConfig().ConfidenceThreshold
}

// GetChainDepth returns the current chain depth limit.
func GetChainDepth() int {
	return GetMapperConfig().ChainDepth
}

// GetTimeoutSeconds returns the current timeout in seconds.
func GetTimeoutSeconds() int {
	return GetMapperConfig().TimeoutSeconds
}

// IsLowConfidence returns true if the given confidence score is below threshold.
func IsLowConfidence(score ConfidenceScore) bool {
	threshold := GetConfidenceThreshold()
	// Map ConfidenceScore (0-3) to 0.0-1.0 range
	normalized := float64(score) / 3.0
	return normalized < threshold
}

// ValidateMapperConfig checks if the current mapper config is valid.
func ValidateMapperConfig() error {
	cfg := GetMapperConfig()
	if cfg.ConfidenceThreshold < 0.0 || cfg.ConfidenceThreshold > 1.0 {
		return fmt.Errorf("confidence_threshold must be between 0.0 and 1.0, got %.2f", cfg.ConfidenceThreshold)
	}
	if cfg.ChainDepth < 1 || cfg.ChainDepth > 10 {
		return fmt.Errorf("chain_depth must be between 1 and 10, got %d", cfg.ChainDepth)
	}
	if cfg.TimeoutSeconds < 1 || cfg.TimeoutSeconds > 300 {
		return fmt.Errorf("timeout_seconds must be between 1 and 300, got %d", cfg.TimeoutSeconds)
	}
	return nil
}

// StartConfigHotReload starts a goroutine that listens for SIGHUP signals
// and reloads the mapper configuration when received.
func StartConfigHotReload() error {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGHUP)

	go func() {
		for range sigCh {
			if err := ReloadMapperConfig(); err != nil {
				fmt.Fprintf(os.Stderr, "[mapper] config hot-reload failed: %v\n", err)
				continue
			}
			fmt.Fprintf(os.Stderr, "[mapper] config hot-reloaded: threshold=%.2f chain_depth=%d timeout=%ds\n",
				GetConfidenceThreshold(), GetChainDepth(), GetTimeoutSeconds())
		}
	}()

	return nil
}

// SetConfigPath sets the config file path for hot reload.
func SetConfigPath(path string) {
	configPath = path
}
