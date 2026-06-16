package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/chaosforge/fhir-contract-generator/internal/config"
)

var (
	ErrPythonNotFound  = errors.New("python3 not found in PATH")
	ErrScriptNotFound  = errors.New("llm_assist.py script not found")
	ErrLLMNotAvailable = errors.New("LLM not available: API key missing or call failed")
	ErrMissingAPIKey   = errors.New("API key is missing: please set OPENAI_API_KEY in .env or config.yaml")
	ErrTimeout         = errors.New("LLM call timed out")
	ErrInvalidResponse = errors.New("invalid LLM response format")
	ErrPythonEnv       = errors.New("Python environment error")
	ErrRateLimited     = errors.New("LLM API rate limited (HTTP 429)")
	ErrAuthFailed      = errors.New("LLM API authentication failed (HTTP 401/403)")
	ErrNetworkError    = errors.New("network error during LLM API call")
	ErrUnexpectedHTTP  = errors.New("unexpected HTTP response from LLM API")
)

type ErrorCategory int

const (
	ErrorCategoryOther ErrorCategory = iota
	ErrorCategoryMissingAPIKey
	ErrorCategoryAuth
	ErrorCategoryRateLimit
	ErrorCategoryTimeout
	ErrorCategoryNetwork
)

type LLMError struct {
	Category ErrorCategory
	Message  string
	Cause    error
}

func (e *LLMError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *LLMError) Unwrap() error {
	return e.Cause
}

func (e *LLMError) Is(target error) bool {
	if target == ErrTimeout {
		if e.Category == ErrorCategoryTimeout {
			return true
		}
		if e.Cause != nil {
			return errors.Is(e.Cause, target)
		}
		return false
	}
	if target == ErrMissingAPIKey || target == ErrRateLimited || target == ErrAuthFailed || target == ErrNetworkError || target == ErrInvalidResponse || target == ErrLLMNotAvailable {
		if e.Cause != nil {
			return errors.Is(e.Cause, target)
		}
		return false
	}
	return false
}

type LLMAssister struct {
	scriptPath  string
	timeout    time.Duration
	apiKey     string
	config     *config.Config
	maxRetries int
	logger     *LLMLogger
}

type LLMRequest struct {
	Fields []LLMField `json:"fields"`
}

type LLMField struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

type LLMResponse struct {
	Suggestions []LLMSuggestion `json:"suggestions"`
	Error       string          `json:"error,omitempty"`
}

type LLMSuggestion struct {
	SourceField    string  `json:"source_field"`
	TargetResource string  `json:"target_resource"`
	TargetField    string  `json:"target_field"`
	Confidence    float64 `json:"confidence"`
	Reason        string  `json:"reason"`
}

type LLMLogger struct {
	enabled bool
	logFunc func(category string, message string)
}

func NewLLMAssister(cfg *config.Config) (*LLMAssister, error) {
	scriptDir := filepath.Join(".", "scripts")
	scriptPath := filepath.Join(scriptDir, "llm_assist.py")

	la := &LLMAssister{
		scriptPath:  scriptPath,
		timeout:    30 * time.Second,
		config:     cfg,
		maxRetries: 3,
		logger:     &LLMLogger{enabled: false},
	}

	if cfg.LLM.APIKey != "" {
		la.apiKey = cfg.LLM.APIKey
	}

	return la, nil
}

func (la *LLMAssister) SetLogger(logFunc func(category string, message string)) {
	la.logger = &LLMLogger{enabled: true, logFunc: logFunc}
}

func (la *LLMAssister) log(category, message string) {
	if la.logger != nil && la.logger.enabled && la.logger.logFunc != nil {
		la.logger.logFunc(category, message)
	}
}

func (la *LLMAssister) isAvailable() bool {
	if la.apiKey == "" {
		return false
	}
	if _, err := exec.LookPath("python3"); err != nil {
		if _, err2 := exec.LookPath("python"); err2 != nil {
			return false
		}
	}
	if _, err := os.Stat(la.scriptPath); err != nil {
		return false
	}
	return true
}

func (la *LLMAssister) pythonPath() string {
	if path, err := exec.LookPath("python3"); err == nil {
		return path
	}
	if path, err := exec.LookPath("python"); err == nil {
		return path
	}
	return "python"
}

func (la *LLMAssister) AssistMapping(fields []LLMField) ([]LLMSuggestion, error) {
	if la.apiKey == "" {
		la.log("AUTH", "API key is missing, returning explicit error")
		return nil, &LLMError{Category: ErrorCategoryMissingAPIKey, Message: ErrMissingAPIKey.Error()}
	}

	if !la.isAvailable() {
		la.log("AUTH", "API key present but LLM not available (script or Python not found)")
		return nil, &LLMError{Category: ErrorCategoryMissingAPIKey, Message: ErrMissingAPIKey.Error()}
	}

	req := LLMRequest{Fields: fields}
	reqBytes, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	var lastErr error
	for attempt := 0; attempt <= la.maxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(math.Pow(2, float64(attempt-1))) * time.Second
			la.log("RETRY", fmt.Sprintf("Attempt %d failed, backing off %v before retry", attempt, backoff))
			time.Sleep(backoff)
		}

		suggestions, err := la.executeRequest(reqBytes)
		if err == nil {
			if attempt > 0 {
				la.log("RETRY", fmt.Sprintf("Succeeded on attempt %d after prior failures", attempt+1))
			}
			return suggestions, nil
		}

		lastErr = err

		if attempt < la.maxRetries {
			switch categorizeError(err) {
			case ErrorCategoryRateLimit, ErrorCategoryNetwork, ErrorCategoryTimeout:
				la.log("RETRY", fmt.Sprintf("Attempt %d error (retryable): %v", attempt, err))
				continue
			default:
				la.log("ERROR", fmt.Sprintf("Attempt %d error (non-retryable): %v", attempt, err))
				break
			}
		}
	}

	la.log("ERROR", fmt.Sprintf("All %d attempts exhausted, last error: %v", la.maxRetries+1, lastErr))
	return nil, lastErr
}

func (la *LLMAssister) executeRequest(reqBytes []byte) ([]LLMSuggestion, error) {
	ctx, cancel := context.WithTimeout(context.Background(), la.timeout)
	defer cancel()

	pythonCmd := la.pythonPath()
	cmd := exec.CommandContext(ctx, pythonCmd, la.scriptPath)
	cmd.Stdin = &bytesReader{data: reqBytes}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return nil, &LLMError{Category: ErrorCategoryTimeout, Message: ErrTimeout.Error()}
		}
		if stderr.Len() > 0 {
			stderrStr := stderr.String()
			if strings.Contains(stderrStr, "OPENAI_API_KEY") || strings.Contains(stderrStr, "not set") {
				la.log("AUTH", fmt.Sprintf("Python script reports missing API key: %s", stderrStr))
				return nil, &LLMError{Category: ErrorCategoryMissingAPIKey, Message: ErrMissingAPIKey.Error()}
			}
			if strings.Contains(stderrStr, "429") || strings.Contains(stderrStr, "rate") {
				return nil, &LLMError{Category: ErrorCategoryRateLimit, Message: ErrRateLimited.Error(), Cause: err}
			}
			if strings.Contains(stderrStr, "401") || strings.Contains(stderrStr, "403") || strings.Contains(stderrStr, "auth") {
				return nil, &LLMError{Category: ErrorCategoryAuth, Message: ErrAuthFailed.Error(), Cause: err}
			}
			if strings.Contains(stderrStr, "connection") || strings.Contains(stderrStr, "network") || strings.Contains(stderrStr, "timeout") {
				return nil, &LLMError{Category: ErrorCategoryNetwork, Message: ErrNetworkError.Error(), Cause: err}
			}
			return nil, &LLMError{Category: ErrorCategoryOther, Message: ErrPythonEnv.Error() + ": " + stderrStr, Cause: err}
		}
		return nil, &LLMError{Category: ErrorCategoryOther, Message: ErrPythonEnv.Error(), Cause: err}
	}

	var resp LLMResponse
	if err := json.Unmarshal(stdout.Bytes(), &resp); err != nil {
		return nil, &LLMError{Category: ErrorCategoryOther, Message: ErrInvalidResponse.Error(), Cause: err}
	}

	if resp.Error != "" {
		if strings.Contains(resp.Error, "OPENAI_API_KEY") || strings.Contains(resp.Error, "not set") {
			return nil, &LLMError{Category: ErrorCategoryMissingAPIKey, Message: ErrMissingAPIKey.Error()}
		}
		if strings.Contains(resp.Error, "429") || strings.Contains(resp.Error, "rate") {
			return nil, &LLMError{Category: ErrorCategoryRateLimit, Message: ErrRateLimited.Error()}
		}
		if strings.Contains(resp.Error, "401") || strings.Contains(resp.Error, "403") {
			return nil, &LLMError{Category: ErrorCategoryAuth, Message: ErrAuthFailed.Error()}
		}
		if strings.Contains(resp.Error, "timeout") || strings.Contains(resp.Error, "connection") || strings.Contains(resp.Error, "network") {
			return nil, &LLMError{Category: ErrorCategoryNetwork, Message: ErrNetworkError.Error()}
		}
		return nil, &LLMError{Category: ErrorCategoryOther, Message: fmt.Sprintf("%v: %s", ErrLLMNotAvailable, resp.Error)}
	}

	return resp.Suggestions, nil
}

func categorizeError(err error) ErrorCategory {
	var llmErr *LLMError
	if errors.As(err, &llmErr) {
		return llmErr.Category
	}
	if errors.Is(err, ErrTimeout) {
		return ErrorCategoryTimeout
	}
	if errors.Is(err, ErrMissingAPIKey) {
		return ErrorCategoryMissingAPIKey
	}
	if errors.Is(err, ErrRateLimited) {
		return ErrorCategoryRateLimit
	}
	if errors.Is(err, ErrAuthFailed) {
		return ErrorCategoryAuth
	}
	if errors.Is(err, ErrNetworkError) {
		return ErrorCategoryNetwork
	}
	return ErrorCategoryOther
}

func GetErrorCategory(err error) ErrorCategory {
	return categorizeError(err)
}

func GetErrorMessage(err error) string {
	if err == nil {
		return ""
	}
	var llmErr *LLMError
	if errors.As(err, &llmErr) {
		return llmErr.Message
	}
	return err.Error()
}

type bytesReader struct {
	data []byte
	pos  int
}

func (b *bytesReader) Read(p []byte) (n int, err error) {
	if b.pos >= len(b.data) {
		return 0, io.EOF
	}
	n = copy(p, b.data[b.pos:])
	b.pos += n
	return n, nil
}

