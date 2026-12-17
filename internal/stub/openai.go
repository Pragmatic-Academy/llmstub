package stub

import (
	"encoding/json"
	"net/http"
	"time"
)

// OpenAIMessage represents a message in an OpenAI Chat Completions request.
type OpenAIMessage struct {
	Role    string          `json:"role"`
	Content json.RawMessage `json:"content"`
	Name    string          `json:"name,omitempty"`
}

// OpenAIResponseFormat represents response_format in an OpenAI request.
type OpenAIResponseFormat struct {
	Type       string          `json:"type"`
	JSONSchema json.RawMessage `json:"json_schema,omitempty"`
}

// OpenAIRequest represents the OpenAI /v1/chat/completions request payload.
type OpenAIRequest struct {
	Model               string                `json:"model"`
	Messages            []OpenAIMessage       `json:"messages"`
	Temperature         *float64              `json:"temperature,omitempty"`
	TopP                *float64              `json:"top_p,omitempty"`
	N                   *int                  `json:"n,omitempty"`
	Stream              bool                  `json:"stream,omitempty"`
	Stop                json.RawMessage       `json:"stop,omitempty"`
	MaxCompletionTokens *int                  `json:"max_completion_tokens,omitempty"`
	MaxTokens           *int                  `json:"max_tokens,omitempty"`
	ResponseFormat      *OpenAIResponseFormat `json:"response_format,omitempty"`
	Tools               []json.RawMessage     `json:"tools,omitempty"`
	ToolChoice          json.RawMessage       `json:"tool_choice,omitempty"`
	ServiceTier         string                `json:"service_tier,omitempty"`
	ReasoningEffort     string                `json:"reasoning_effort,omitempty"`
	Seed                *int64                `json:"seed,omitempty"`
	User                string                `json:"user,omitempty"`
}

// OpenAIResponseMessage represents the assistant message in an OpenAI response.
type OpenAIResponseMessage struct {
	Role    string  `json:"role"`
	Content string  `json:"content"`
	Refusal *string `json:"refusal"`
}

// OpenAIChoice represents one completion choice in an OpenAI response.
type OpenAIChoice struct {
	Index        int                   `json:"index"`
	Message      OpenAIResponseMessage `json:"message"`
	Logprobs     any                   `json:"logprobs"`
	FinishReason string                `json:"finish_reason"`
}

// OpenAIPromptTokensDetails breaks down prompt token usage.
type OpenAIPromptTokensDetails struct {
	CachedTokens int `json:"cached_tokens"`
	AudioTokens  int `json:"audio_tokens"`
}

// OpenAICompletionTokensDetails breaks down completion token usage.
type OpenAICompletionTokensDetails struct {
	ReasoningTokens          int `json:"reasoning_tokens"`
	AudioTokens              int `json:"audio_tokens"`
	AcceptedPredictionTokens int `json:"accepted_prediction_tokens"`
	RejectedPredictionTokens int `json:"rejected_prediction_tokens"`
}

// OpenAIUsage reports token counts for an OpenAI completion.
type OpenAIUsage struct {
	PromptTokens            int                           `json:"prompt_tokens"`
	CompletionTokens        int                           `json:"completion_tokens"`
	TotalTokens             int                           `json:"total_tokens"`
	PromptTokensDetails     OpenAIPromptTokensDetails     `json:"prompt_tokens_details"`
	CompletionTokensDetails OpenAICompletionTokensDetails `json:"completion_tokens_details"`
}

// OpenAIResponse represents the OpenAI /v1/chat/completions response payload.
type OpenAIResponse struct {
	ID                string         `json:"id"`
	Object            string         `json:"object"`
	Created           int64          `json:"created"`
	Model             string         `json:"model"`
	Choices           []OpenAIChoice `json:"choices"`
	Usage             OpenAIUsage    `json:"usage"`
	ServiceTier       string         `json:"service_tier"`
	SystemFingerprint string         `json:"system_fingerprint"`
}

// OpenAIErrorDetail describes an error in OpenAI's error envelope.
type OpenAIErrorDetail struct {
	Message string  `json:"message"`
	Type    string  `json:"type"`
	Param   *string `json:"param"`
	Code    *string `json:"code"`
}

// OpenAIErrorResponse is the standard OpenAI error response envelope.
type OpenAIErrorResponse struct {
	Error OpenAIErrorDetail `json:"error"`
}

func writeOpenAIError(w http.ResponseWriter, status int, message, errType string) {
	writeJSON(w, status, OpenAIErrorResponse{
		Error: OpenAIErrorDetail{
			Message: message,
			Type:    errType,
		},
	})
}

func (s *Server) handleOpenAI(w http.ResponseWriter, r *http.Request) {
	var req OpenAIRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeOpenAIError(w, http.StatusBadRequest, "invalid JSON request body: "+err.Error(), "invalid_request_error")
		return
	}
	if req.Model == "" {
		writeOpenAIError(w, http.StatusBadRequest, "you must provide a model parameter", "invalid_request_error")
		return
	}
	if len(req.Messages) == 0 {
		writeOpenAIError(w, http.StatusBadRequest, "messages must be a non-empty array", "invalid_request_error")
		return
	}

	content, err := s.gen.NextJSON()
	if err != nil {
		writeOpenAIError(w, http.StatusInternalServerError, "failed to generate stub payload", "server_error")
		return
	}

	tier := req.ServiceTier
	if tier == "" || tier == "auto" {
		tier = "default"
	}

	resp := OpenAIResponse{
		ID:      randomHexID("chatcmpl-", 12),
		Object:  "chat.completion",
		Created: time.Now().Unix(),
		Model:   req.Model,
		Choices: []OpenAIChoice{
			{
				Index: 0,
				Message: OpenAIResponseMessage{
					Role:    "assistant",
					Content: content,
					Refusal: nil,
				},
				Logprobs:     nil,
				FinishReason: "stop",
			},
		},
		Usage: OpenAIUsage{
			PromptTokens:     32,
			CompletionTokens: 24,
			TotalTokens:      56,
		},
		ServiceTier:       tier,
		SystemFingerprint: "fp_llmstub_01",
	}

	writeJSON(w, http.StatusOK, resp)
}
