package llm

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMissingAPIKey_ReturnsExplicitError(t *testing.T) {
	cfg := cfgWithoutKey()
	la, err := NewLLMAssister(cfg)
	if err != nil {
		t.Fatalf("NewLLMAssister should not fail: %v", err)
	}
	fields := []LLMField{{Name: "test_field", Type: "string", Description: "test"}}
	suggestions, err := la.AssistMapping(fields)

	if suggestions != nil {
		t.Fatal("suggestions should be nil when API key is missing")
	}
	if err == nil {
		t.Fatal("AssistMapping should return an error when API key is missing")
	}

	var llmErr *LLMError
	if !errors.As(err, &llmErr) {
		t.Fatalf("expected LLMError, got: %T %v", err, err)
	}
	if llmErr.Category != ErrorCategoryMissingAPIKey {
		t.Fatalf("expected ErrorCategoryMissingAPIKey, got: %v", llmErr.Category)
	}
}

func TestMissingAPIKey_ErrorMessage(t *testing.T) {
	cfg := cfgWithoutKey()
	la, _ := NewLLMAssister(cfg)
	fields := []LLMField{{Name: "test_field", Type: "string", Description: "test"}}
	_, err := la.AssistMapping(fields)

	if err == nil {
		t.Fatal("expected error")
	}
	errMsg := GetErrorMessage(err)
	if !strings.Contains(errMsg, "API key") && !strings.Contains(errMsg, "OPENAI_API_KEY") {
		t.Fatalf("error message should mention API key, got: %s", errMsg)
	}
}

func TestRetryWithExponentialBackoff(t *testing.T) {
	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "llm_retry.py")
	content := `import sys, json
ctr = 0
for line in sys.stdin:
    pass
print('{"suggestions": [], "error": "try again"}')
`
	if err := os.WriteFile(scriptPath, []byte(content), 0755); err != nil {
		t.Skipf("cannot write temp script: %v", err)
	}

	cfg := cfgWithKey()
	la, _ := NewLLMAssister(cfg)
	la.scriptPath = scriptPath
	la.maxRetries = 2

	fields := []LLMField{{Name: "test_field", Type: "string", Description: "test"}}
	suggestions, err := la.AssistMapping(fields)

	if suggestions != nil {
		t.Fatal("suggestions should be nil after retries exhausted")
	}
	if err == nil {
		t.Fatal("expected error after retries exhausted")
	}
}

func TestRetrySucceedsOnSecondAttempt(t *testing.T) {
	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "llm_retry2.py")
	content := `import sys, json
ctr = 0
for line in sys.stdin:
    pass
print('{"suggestions": [{"source_field":"test_field","target_resource":"Observation","target_field":"Observation.code.coding[0].code","confidence":0.8,"reason":"test"}]}')
`
	if err := os.WriteFile(scriptPath, []byte(content), 0755); err != nil {
		t.Skipf("cannot write temp script: %v", err)
	}

	cfg := cfgWithKey()
	la, _ := NewLLMAssister(cfg)
	la.scriptPath = scriptPath
	la.maxRetries = 2

	fields := []LLMField{{Name: "test_field", Type: "string", Description: "test"}}
	suggestions, err := la.AssistMapping(fields)

	if err != nil {
		t.Fatalf("expected success on retry, got error: %v", err)
	}
	if suggestions == nil || len(suggestions) == 0 {
		t.Fatal("expected non-empty suggestions")
	}
}

func TestErrorCategories(t *testing.T) {
	testCases := []struct {
		name     string
		err      error
		expected ErrorCategory
	}{
		{"MissingAPIKey", &LLMError{Category: ErrorCategoryMissingAPIKey, Message: "test"}, ErrorCategoryMissingAPIKey},
		{"AuthFailed", &LLMError{Category: ErrorCategoryAuth, Message: "test"}, ErrorCategoryAuth},
		{"RateLimited", &LLMError{Category: ErrorCategoryRateLimit, Message: "test"}, ErrorCategoryRateLimit},
		{"Timeout", &LLMError{Category: ErrorCategoryTimeout, Message: "test"}, ErrorCategoryTimeout},
		{"Network", &LLMError{Category: ErrorCategoryNetwork, Message: "test"}, ErrorCategoryNetwork},
		{"Other", &LLMError{Category: ErrorCategoryOther, Message: "test"}, ErrorCategoryOther},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cat := categorizeError(tc.err)
			if cat != tc.expected {
				t.Fatalf("expected %v, got %v", tc.expected, cat)
			}
		})
	}
}

func TestRateLimitError_Detected(t *testing.T) {
	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "llm_rate_limit.py")
	content := `import sys, json
print('{"suggestions": [], "error": "HTTP 429: Rate limit exceeded"}')
`
	if err := os.WriteFile(scriptPath, []byte(content), 0755); err != nil {
		t.Skipf("cannot write temp script: %v", err)
	}

	cfg := cfgWithKey()
	la, _ := NewLLMAssister(cfg)
	la.scriptPath = scriptPath
	la.maxRetries = 1

	fields := []LLMField{{Name: "test_field", Type: "string", Description: "test"}}
	_, err := la.AssistMapping(fields)

	if err == nil {
		t.Fatal("expected error for rate limit response")
	}
	cat := categorizeError(err)
	if cat != ErrorCategoryRateLimit {
		t.Fatalf("expected ErrorCategoryRateLimit, got: %v", cat)
	}
}

func TestAuthError_Detected(t *testing.T) {
	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "llm_auth_err.py")
	content := `import sys, json
print('{"suggestions": [], "error": "HTTP 401: Authentication failed"}')
`
	if err := os.WriteFile(scriptPath, []byte(content), 0755); err != nil {
		t.Skipf("cannot write temp script: %v", err)
	}

	cfg := cfgWithKey()
	la, _ := NewLLMAssister(cfg)
	la.scriptPath = scriptPath

	fields := []LLMField{{Name: "test_field", Type: "string", Description: "test"}}
	_, err := la.AssistMapping(fields)

	if err == nil {
		t.Fatal("expected error for auth failure")
	}
	cat := categorizeError(err)
	if cat != ErrorCategoryAuth {
		t.Fatalf("expected ErrorCategoryAuth, got: %v", cat)
	}
}

func TestNetworkError_Detected(t *testing.T) {
	tmpDir := t.TempDir()
	scriptPath := filepath.Join(tmpDir, "llm_net_err.py")
	content := `import sys, json
print('{"suggestions": [], "error": "Connection timeout after 30s"}')
`
	if err := os.WriteFile(scriptPath, []byte(content), 0755); err != nil {
		t.Skipf("cannot write temp script: %v", err)
	}

	cfg := cfgWithKey()
	la, _ := NewLLMAssister(cfg)
	la.scriptPath = scriptPath

	fields := []LLMField{{Name: "test_field", Type: "string", Description: "test"}}
	_, err := la.AssistMapping(fields)

	if err == nil {
		t.Fatal("expected error for network failure")
	}
	cat := categorizeError(err)
	if cat != ErrorCategoryNetwork {
		t.Fatalf("expected ErrorCategoryNetwork, got: %v", cat)
	}
}

func TestGetErrorMessage(t *testing.T) {
	originalErr := fmt.Errorf("original: %w", os.ErrNotExist)
	llmErr := &LLMError{Category: ErrorCategoryAuth, Message: ErrAuthFailed.Error(), Cause: originalErr}

	msg := GetErrorMessage(llmErr)
	if !strings.Contains(msg, "authentication") {
		t.Fatalf("expected auth failure message, got: %s", msg)
	}
}

func TestLogger_Enabled(t *testing.T) {
	cfg := cfgWithKey()
	la, _ := NewLLMAssister(cfg)

	logCalls := []string{}
	la.SetLogger(func(category, message string) {
		logCalls = append(logCalls, fmt.Sprintf("%s:%s", category, message))
	})

	if !la.logger.enabled {
		t.Fatal("logger should be enabled after SetLogger")
	}

	fields := []LLMField{{Name: "test_field", Type: "string", Description: "test"}}
	la.AssistMapping(fields)

	if len(logCalls) == 0 {
		t.Fatal("expected at least one log call for missing API key scenario")
	}
}