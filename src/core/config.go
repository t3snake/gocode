package core

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"net/url"
	"strings"
	"time"
)

// Settings contains the user-editable values in settings.json.
type Settings struct {
	StreamTimeout        time.Duration `json:"stream-timeout"`
	ToolExecutionTimeout time.Duration `json:"tool-execution-timeout"`
	JevRequestTimeout    time.Duration `json:"jev-request-timeout"`

	MessageSizeLimit        int `json:"message-size-limit"`
	ToolResultLogTruncLimit int `json:"tool-result-log-trunc-limit"`

	JevModelName     string `json:"jev-model-name"`
	JevEndpoint      string `json:"jev-endpoint"`
	LocalLlmEndpoint string `json:"local-llm-endpoint"`
	ModelName        string `json:"model-name"`
}

func DefaultSettings() Settings {
	return Settings{
		StreamTimeout:           5 * time.Minute,
		ToolExecutionTimeout:    5 * time.Minute,
		JevRequestTimeout:       5 * time.Second,
		MessageSizeLimit:        255,
		ToolResultLogTruncLimit: 300,
		JevModelName:            "jev-latest",
		JevEndpoint:             "https://api.typesafe.ai/v1/systemone",
		LocalLlmEndpoint:        "http://localhost:8080/v1",
		ModelName:               "system",
	}
}

func (s Settings) Validate() error {
	if s.StreamTimeout <= 0 || s.ToolExecutionTimeout <= 0 || s.JevRequestTimeout <= 0 {
		return errors.New("timeouts must be positive")
	}
	// A new chat needs a system message, a user prompt and a reply.
	if s.MessageSizeLimit < 3 {
		return errors.New("message-size-limit must be at least 3")
	}
	if s.ToolResultLogTruncLimit < 0 {
		return errors.New("tool-result-log-trunc-limit cannot be negative")
	}
	if strings.TrimSpace(s.ModelName) == "" || strings.TrimSpace(s.JevModelName) == "" {
		return errors.New("model-name and jev-model-name cannot be empty")
	}
	if !validEndpoint(s.LocalLlmEndpoint) {
		return errors.New("local-llm-endpoint must be an HTTP or HTTPS URL")
	}
	if !validEndpoint(s.JevEndpoint) {
		return errors.New("jev-endpoint must be an HTTP or HTTPS URL")
	}
	return nil
}

func validEndpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	return err == nil && u.Hostname() != "" && (u.Scheme == "http" || u.Scheme == "https")
}

// Keep durations as time.Duration in Go and strings such as "5m" in settings.json.
var settings_json = json.JoinOptions(
	jsontext.WithIndent("  "),
	json.WithMarshalers(json.MarshalFunc(marshalDuration)),
	json.WithUnmarshalers(json.UnmarshalFunc(unmarshalDuration)),
)

func marshalDuration(d time.Duration) ([]byte, error) {
	return json.Marshal(d.String())
}

func unmarshalDuration(data []byte, d *time.Duration) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	value, err := time.ParseDuration(text)
	if err != nil {
		return err
	}
	*d = value
	return nil
}
