package config

import (
	"fmt"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	FHIRVersion string
	Mapper     MapperConfig
	LLM        LLMConfig
}

type MapperConfig struct {
	ConfidenceThreshold float64
	ChainDepth          int
	TimeoutSeconds      int
}

type LLMConfig struct {
	APIKey            string
	Model             string
	MaxTokens         int
	TimeoutSeconds    int
}

func Load(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath)
	viper.SetConfigType("yaml")

	viper.SetDefault("FHIR_VERSION", "R4")
	viper.SetDefault("mapper.confidence_threshold", 0.7)
	viper.SetDefault("mapper.chain_depth", 3)
	viper.SetDefault("mapper.timeout_seconds", 30)
	viper.SetDefault("llm.model", "gpt-4o")
	viper.SetDefault("llm.max_tokens", 2048)
	viper.SetDefault("llm.timeout_seconds", 30)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(*os.PathError); ok {
			return &Config{
				FHIRVersion: "R4",
				Mapper: MapperConfig{
					ConfidenceThreshold: 0.7,
					ChainDepth:          3,
					TimeoutSeconds:      30,
				},
				LLM: LLMConfig{
					Model:          "gpt-4o",
					MaxTokens:      2048,
					TimeoutSeconds: 30,
				},
			}, nil
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	cfg := &Config{}
	cfg.FHIRVersion = viper.GetString("FHIR_VERSION")
	cfg.Mapper.ConfidenceThreshold = viper.GetFloat64("mapper.confidence_threshold")
	cfg.Mapper.ChainDepth = viper.GetInt("mapper.chain_depth")
	cfg.Mapper.TimeoutSeconds = viper.GetInt("mapper.timeout_seconds")
	cfg.LLM.APIKey = viper.GetString("llm.api_key")
	cfg.LLM.Model = viper.GetString("llm.model")
	cfg.LLM.MaxTokens = viper.GetInt("llm.max_tokens")
	cfg.LLM.TimeoutSeconds = viper.GetInt("llm.timeout_seconds")

	return cfg, nil
}