package mock

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func assertValidPayloadJSON(t *testing.T, raw string) {
	t.Helper()
	var p Payload
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatalf("expected valid Payload JSON, got %q: %v", raw, err)
	}
	if !slices.Contains(Categories[:], p.Category) {
		t.Fatalf("unexpected category %q", p.Category)
	}
	if !slices.Contains(Texts[:], p.Text) {
		t.Fatalf("unexpected text %q", p.Text)
	}
}

func doRequest(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestGeneratorDistribution(t *testing.T) {
	gen := NewGenerator()
	seenCategories := make(map[string]bool)
	seenTexts := make(map[string]bool)

	for range 200 {
		p := gen.Next()
		if !slices.Contains(Categories[:], p.Category) {
			t.Fatalf("invalid category %q", p.Category)
		}
		if !slices.Contains(Texts[:], p.Text) {
			t.Fatalf("invalid text %q", p.Text)
		}
		seenCategories[p.Category] = true
		seenTexts[p.Text] = true
	}

	if len(seenCategories) < 2 {
		t.Fatalf("expected randomized categories, saw only %d", len(seenCategories))
	}
	if len(seenTexts) < 2 {
		t.Fatalf("expected randomized texts, saw only %d", len(seenTexts))
	}
}

func TestOpenAIEndpoint(t *testing.T) {
	srv := NewServer(nil)
	h := srv.Handler()

	t.Run("valid request", func(t *testing.T) {
		body := `{
			"model": "gpt-4o",
			"messages": [
				{"role": "developer", "content": "Classify input"},
				{"role": "user", "content": "Where is my invoice?"}
			],
			"max_completion_tokens": 128,
			"response_format": {
				"type": "json_schema",
				"json_schema": {
					"name": "classification",
					"strict": true,
					"schema": {
						"type": "object",
						"properties": {
							"category": {"type": "string"},
							"text": {"type": "string"}
						},
						"required": ["category", "text"],
						"additionalProperties": false
					}
				}
			}
		}`
		rec := doRequest(t, h, http.MethodPost, "/v1/chat/completions", body)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		var resp OpenAIResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if resp.Object != "chat.completion" {
			t.Fatalf("unexpected object %q", resp.Object)
		}
		if resp.Model != "gpt-4o" {
			t.Fatalf("unexpected model %q", resp.Model)
		}
		if len(resp.Choices) != 1 {
			t.Fatalf("expected 1 choice, got %d", len(resp.Choices))
		}
		if resp.Choices[0].Message.Role != "assistant" || resp.Choices[0].FinishReason != "stop" {
			t.Fatalf("unexpected choice metadata: %+v", resp.Choices[0])
		}
		assertValidPayloadJSON(t, resp.Choices[0].Message.Content)
	})

	t.Run("missing model", func(t *testing.T) {
		rec := doRequest(t, h, http.MethodPost, "/v1/chat/completions", `{"messages":[{"role":"user","content":"hi"}]}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})

	t.Run("empty messages", func(t *testing.T) {
		rec := doRequest(t, h, http.MethodPost, "/v1/chat/completions", `{"model":"gpt-4o","messages":[]}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})
}

func TestClaudeEndpoint(t *testing.T) {
	srv := NewServer(nil)
	h := srv.Handler()

	t.Run("valid request", func(t *testing.T) {
		body := `{
			"model": "claude-sonnet-4-5",
			"max_tokens": 256,
			"system": "Return JSON.",
			"messages": [
				{"role": "user", "content": "App crashes on login"}
			],
			"output_config": {
				"format": {
					"type": "json_schema",
					"schema": {
						"type": "object",
						"properties": {
							"category": {"type": "string"},
							"text": {"type": "string"}
						},
						"required": ["category", "text"],
						"additionalProperties": false
					}
				}
			}
		}`
		rec := doRequest(t, h, http.MethodPost, "/v1/messages", body)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		var resp ClaudeResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if resp.Type != "message" || resp.Role != "assistant" || resp.StopReason != "end_turn" {
			t.Fatalf("unexpected response metadata: %+v", resp)
		}
		if resp.Model != "claude-sonnet-4-5" {
			t.Fatalf("unexpected model %q", resp.Model)
		}
		if len(resp.Content) != 1 || resp.Content[0].Type != "text" {
			t.Fatalf("unexpected content blocks: %+v", resp.Content)
		}
		assertValidPayloadJSON(t, resp.Content[0].Text)
	})

	t.Run("missing max_tokens", func(t *testing.T) {
		rec := doRequest(t, h, http.MethodPost, "/v1/messages", `{"model":"claude-sonnet-4-5","messages":[{"role":"user","content":"hi"}]}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})
}

func TestGeminiEndpoint(t *testing.T) {
	srv := NewServer(nil)
	h := srv.Handler()

	t.Run("valid request", func(t *testing.T) {
		body := `{
			"contents": [
				{"role": "user", "parts": [{"text": "Need help resetting password"}]}
			],
			"generationConfig": {
				"responseMimeType": "application/json",
				"responseSchema": {
					"type": "OBJECT",
					"properties": {
						"category": {"type": "STRING"},
						"text": {"type": "STRING"}
					},
					"required": ["category", "text"]
				}
			}
		}`
		rec := doRequest(t, h, http.MethodPost, "/v1beta/models/gemini-2.5-flash:generateContent", body)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
		}

		var resp GeminiResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if resp.ModelVersion != "gemini-2.5-flash" {
			t.Fatalf("unexpected modelVersion %q", resp.ModelVersion)
		}
		if len(resp.Candidates) != 1 || resp.Candidates[0].FinishReason != "STOP" {
			t.Fatalf("unexpected candidates: %+v", resp.Candidates)
		}
		if len(resp.Candidates[0].Content.Parts) != 1 {
			t.Fatalf("expected 1 part, got %d", len(resp.Candidates[0].Content.Parts))
		}
		assertValidPayloadJSON(t, resp.Candidates[0].Content.Parts[0].Text)
	})

	t.Run("unsupported action", func(t *testing.T) {
		rec := doRequest(t, h, http.MethodPost, "/v1beta/models/gemini-2.5-flash:unknown", `{"contents":[{"parts":[{"text":"hi"}]}]}`)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
	})

	t.Run("empty contents", func(t *testing.T) {
		rec := doRequest(t, h, http.MethodPost, "/v1beta/models/gemini-2.5-flash:generateContent", `{"contents":[]}`)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rec.Code)
		}
	})
}
