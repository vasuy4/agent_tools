package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultOllamaBaseURL  = "http://localhost:11434"
	defaultModel          = "gpt-oss:20b"
	defaultRequestTimeout = 120 * time.Second
	defaultMaxSteps       = 8
	defaultOpenAIToken    = "ollama"
)

// DemoMode определяет, какое демо должен запускать entrypoint.
type DemoMode string

const (
	// DemoModeAll запускает и минимальный, и библиотечный пример.
	DemoModeAll DemoMode = "all"
	// DemoModeMinimal запускает только пример с ручным JSON-loop.
	DemoModeMinimal DemoMode = "minimal"
	// DemoModeLibrary запускает только airline-пример на базе langchaingo.
	DemoModeLibrary DemoMode = "library"
)

// Config содержит runtime-настройки демо-приложения.
type Config struct {
	OllamaBaseURL       string
	OllamaOpenAIBaseURL string
	Model               string
	OpenAIToken         string
	RequestTimeout      time.Duration
	MaxSteps            int
	DemoMode            DemoMode
}

// Load читает конфигурацию из переменных окружения и подставляет безопасные значения по умолчанию.
func Load() (Config, error) {
	ollamaBaseURL, err := normalizeURL(getEnv("OLLAMA_BASE_URL", defaultOllamaBaseURL))
	if err != nil {
		return Config{}, fmt.Errorf("invalid OLLAMA_BASE_URL: %w", err)
	}

	ollamaOpenAIBaseURL := getEnv("OLLAMA_OPENAI_BASE_URL", deriveOpenAIBaseURL(ollamaBaseURL))
	ollamaOpenAIBaseURL, err = normalizeURL(ollamaOpenAIBaseURL)
	if err != nil {
		return Config{}, fmt.Errorf("invalid OLLAMA_OPENAI_BASE_URL: %w", err)
	}

	timeout, err := loadDuration("OLLAMA_TIMEOUT", defaultRequestTimeout)
	if err != nil {
		return Config{}, err
	}

	maxSteps, err := loadInt("AGENT_MAX_STEPS", defaultMaxSteps)
	if err != nil {
		return Config{}, err
	}

	demoMode := DemoMode(strings.ToLower(getEnv("AGENT_DEMO", string(DemoModeAll))))
	switch demoMode {
	case DemoModeAll, DemoModeMinimal, DemoModeLibrary:
	default:
		return Config{}, fmt.Errorf("unsupported AGENT_DEMO %q", demoMode)
	}

	return Config{
		OllamaBaseURL:       ollamaBaseURL,
		OllamaOpenAIBaseURL: ollamaOpenAIBaseURL,
		Model:               getEnv("OLLAMA_MODEL", defaultModel),
		OpenAIToken:         getEnv("OPENAI_API_KEY", defaultOpenAIToken),
		RequestTimeout:      timeout,
		MaxSteps:            maxSteps,
		DemoMode:            demoMode,
	}, nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}

func loadDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}

	return value, nil
}

func loadInt(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}

	if value <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}

	return value, nil
}

func normalizeURL(raw string) (string, error) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", err
	}

	if parsed.Scheme == "" || parsed.Host == "" {
		return "", fmt.Errorf("expected absolute URL, got %q", raw)
	}

	return strings.TrimRight(parsed.String(), "/"), nil
}

func deriveOpenAIBaseURL(baseURL string) string {
	return strings.TrimRight(baseURL, "/") + "/v1"
}
