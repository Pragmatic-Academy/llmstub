package stub

import (
	"encoding/json"
	"net/http"
)

// ClaudeMessage represents a message in an Anthropic Messages API request.
type ClaudeMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
}

// ClaudeOutputFormat represents output_config.format for structured outputs.
type ClaudeOutputFormat struct {
	Type   string          `json:"type"`
	Schema json.RawMessage `json:"schema,omitempty"`
}

// ClaudeOutputConfig represents output_config in an Anthropic request.
type ClaudeOutputConfig struct {
	Format *ClaudeOutputFormat `json:"format,omitempty"`
}

// ClaudeRequest represents the Anthropic /v1/messages request payload.
type ClaudeRequest struct {
	Model         string              `json:"model"`
	MaxTokens     int                 `json:"max_tokens"`
	Messages      []ClaudeMessage     `json:"messages"`
	System        json.RawMessage     `json:"system,omitempty"`
	OutputConfig  *ClaudeOutputConfig `json:"output_config,omitempty"`
	Temperature   *float64            `json:"temperature,omitempty"`
	TopP          *float64            `json:"top_p,omitempty"`
	TopK          *int                `json:"top_k,omitempty"`
	StopSequences []string            `json:"stop_sequences,omitempty"`
	Stream        bool                `json:"stream,omitempty"`
	Tools         []json.RawMessage   `json:"tools,omitempty"`
	ToolChoice    json.RawMessage     `json:"tool_choice,omitempty"`
	Thinking      json.RawMessage     `json:"thinking,omitempty"`
	Metadata      json.RawMessage     `json:"metadata,omitempty"`
}

// ClaudeContentBlock represents a content block in an Anthropic response.
type ClaudeContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ClaudeOutputTokensDetails breaks down output token usage.
type ClaudeOutputTokensDetails struct {
	ThinkingTokens int `json:"thinking_tokens"`
}

// ClaudeUsage reports token counts for an Anthropic Messages response.
type ClaudeUsage struct {
	InputTokens              int                       `json:"input_tokens"`
	OutputTokens             int                       `json:"output_tokens"`
	CacheCreationInputTokens int                       `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int                       `json:"cache_read_input_tokens"`
	OutputTokensDetails      ClaudeOutputTokensDetails `json:"output_tokens_details"`
}

// ClaudeResponse represents the Anthropic /v1/messages response payload.
type ClaudeResponse struct {
	ID           string               `json:"id"`
	Type         string               `json:"type"`
	Role         string               `json:"role"`
	Model        string               `json:"model"`
	Content      []ClaudeContentBlock `json:"content"`
	StopReason   string               `json:"stop_reason"`
	StopSequence *string              `json:"stop_sequence"`
	Usage        ClaudeUsage          `json:"usage"`
}

// ClaudeErrorDetail describes an error in Anthropic's error envelope.
type ClaudeErrorDetail struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// ClaudeErrorResponse is the standard Anthropic error response envelope.
type ClaudeErrorResponse struct {
	Type  string            `json:"type"`
	Error ClaudeErrorDetail `json:"error"`
}

func writeClaudeError(w http.ResponseWriter, status int, errType, message string) {
	writeJSON(w, status, ClaudeErrorResponse{
		Type: "error",
		Error: ClaudeErrorDetail{
			Type:    errType,
			Message: message,
		},
	})
}

func (s *Server) handleClaude(w http.ResponseWriter, r *http.Request) {
	var req ClaudeRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeClaudeError(w, http.StatusBadRequest, "invalid_request_error", "invalid JSON request body: "+err.Error())
		return
	}
	if req.Model == "" {
		writeClaudeError(w, http.StatusBadRequest, "invalid_request_error", "model: field required")
		return
	}
	if req.MaxTokens <= 0 {
		writeClaudeError(w, http.StatusBadRequest, "invalid_request_error", "max_tokens: must be a positive integer")
		return
	}
	if len(req.Messages) == 0 {
		writeClaudeError(w, http.StatusBadRequest, "invalid_request_error", "messages: field required and must be non-empty")
		return
	}

	content, err := s.gen.NextJSON()
	if err != nil {
		writeClaudeError(w, http.StatusInternalServerError, "api_error", "failed to generate stub payload")
		return
	}

	resp := ClaudeResponse{
		ID:    randomHexID("msg_", 12),
		Type:  "message",
		Role:  "assistant",
		Model: req.Model,
		Content: []ClaudeContentBlock{
			{
				Type: "text",
				Text: content,
			},
		},
		StopReason:   "end_turn",
		StopSequence: nil,
		Usage: ClaudeUsage{
			InputTokens:  38,
			OutputTokens: 26,
		},
	}

	writeJSON(w, http.StatusOK, resp)
}
