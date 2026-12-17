package stub

import (
	"encoding/json"
	"net/http"
	"strings"
)

// GeminiPart represents a single part within a Gemini Content object.
type GeminiPart struct {
	Text string `json:"text,omitempty"`
}

// GeminiContent represents a content turn in a Gemini request or response.
type GeminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []GeminiPart `json:"parts"`
}

// GeminiGenerationConfig represents generationConfig in a Gemini request.
type GeminiGenerationConfig struct {
	Temperature      *float64        `json:"temperature,omitempty"`
	TopP             *float64        `json:"topP,omitempty"`
	TopK             *int            `json:"topK,omitempty"`
	CandidateCount   *int            `json:"candidateCount,omitempty"`
	MaxOutputTokens  *int            `json:"maxOutputTokens,omitempty"`
	StopSequences    []string        `json:"stopSequences,omitempty"`
	ResponseMimeType string          `json:"responseMimeType,omitempty"`
	ResponseSchema   json.RawMessage `json:"responseSchema,omitempty"`
	ThinkingConfig   json.RawMessage `json:"thinkingConfig,omitempty"`
}

// GeminiRequest represents the Gemini generateContent request payload.
type GeminiRequest struct {
	Contents          []GeminiContent         `json:"contents"`
	SystemInstruction *GeminiContent          `json:"systemInstruction,omitempty"`
	Tools             []json.RawMessage       `json:"tools,omitempty"`
	ToolConfig        json.RawMessage         `json:"toolConfig,omitempty"`
	SafetySettings    []json.RawMessage       `json:"safetySettings,omitempty"`
	GenerationConfig  *GeminiGenerationConfig `json:"generationConfig,omitempty"`
}

// GeminiCandidate represents a generated candidate in a Gemini response.
type GeminiCandidate struct {
	Content      GeminiContent `json:"content"`
	FinishReason string        `json:"finishReason"`
	Index        int           `json:"index"`
}

// GeminiUsageMetadata reports token counts for a Gemini response.
type GeminiUsageMetadata struct {
	PromptTokenCount     int `json:"promptTokenCount"`
	CandidatesTokenCount int `json:"candidatesTokenCount"`
	TotalTokenCount      int `json:"totalTokenCount"`
}

// GeminiResponse represents the Gemini generateContent response payload.
type GeminiResponse struct {
	Candidates    []GeminiCandidate   `json:"candidates"`
	UsageMetadata GeminiUsageMetadata `json:"usageMetadata"`
	ModelVersion  string              `json:"modelVersion"`
	ResponseID    string              `json:"responseId"`
}

// GeminiErrorDetail describes an error in Gemini's error envelope.
type GeminiErrorDetail struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Status  string `json:"status"`
}

// GeminiErrorResponse is the standard Google API error response envelope.
type GeminiErrorResponse struct {
	Error GeminiErrorDetail `json:"error"`
}

func writeGeminiError(w http.ResponseWriter, code int, status, message string) {
	writeJSON(w, code, GeminiErrorResponse{
		Error: GeminiErrorDetail{
			Code:    code,
			Message: message,
			Status:  status,
		},
	})
}

func (s *Server) handleGemini(w http.ResponseWriter, r *http.Request) {
	target := r.PathValue("target")
	const actionSuffix = ":generateContent"
	if !strings.HasSuffix(target, actionSuffix) {
		writeGeminiError(w, http.StatusNotFound, "NOT_FOUND", "unsupported Gemini endpoint; expected :generateContent")
		return
	}

	model := strings.TrimSuffix(target, actionSuffix)
	if model == "" {
		writeGeminiError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "model name must not be empty")
		return
	}

	var req GeminiRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeGeminiError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "invalid JSON request body: "+err.Error())
		return
	}
	if len(req.Contents) == 0 {
		writeGeminiError(w, http.StatusBadRequest, "INVALID_ARGUMENT", "contents must be a non-empty array")
		return
	}

	content, err := s.gen.NextJSON()
	if err != nil {
		writeGeminiError(w, http.StatusInternalServerError, "INTERNAL", "failed to generate stub payload")
		return
	}

	resp := GeminiResponse{
		Candidates: []GeminiCandidate{
			{
				Content: GeminiContent{
					Role: "model",
					Parts: []GeminiPart{
						{Text: content},
					},
				},
				FinishReason: "STOP",
				Index:        0,
			},
		},
		UsageMetadata: GeminiUsageMetadata{
			PromptTokenCount:     28,
			CandidatesTokenCount: 22,
			TotalTokenCount:      50,
		},
		ModelVersion: model,
		ResponseID:   randomHexID("resp_", 12),
	}

	writeJSON(w, http.StatusOK, resp)
}
