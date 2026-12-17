# llmstub

A zero-dependency Go (`net/http` stdlib) stub backend that replies to requests using the latest request/response schemas for **OpenAI**, **Claude (Anthropic)**, and **Gemini (Google)**.

Each endpoint returns a JSON string inside the provider's native response content field containing two randomly selected fields:

```json
{"category":"<1 of 5 static categories>","text":"<1 of 5 static texts>"}
```

## Endpoints

| Provider | Method & Path | Response content location |
| --- | --- | --- |
| OpenAI | `POST /v1/chat/completions` | `choices[0].message.content` |
| Claude | `POST /v1/messages` | `content[0].text` |
| Gemini | `POST /v1beta/models/{model}:generateContent` | `candidates[0].content.parts[0].text` |

## Running

```bash
go run ./cmd/llmstub -addr :8080
```

You can also configure the listen address via the `LLMSTUB_ADDR` environment variable.

## Example Requests

### OpenAI

```bash
curl -s http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-4o",
    "messages": [{"role": "user", "content": "Classify this ticket"}]
  }'
```

### Claude

```bash
curl -s http://localhost:8080/v1/messages \
  -H "Content-Type: application/json" \
  -d '{
    "model": "claude-sonnet-4-5",
    "max_tokens": 256,
    "messages": [{"role": "user", "content": "Classify this ticket"}]
  }'
```

### Gemini

```bash
curl -s http://localhost:8080/v1beta/models/gemini-2.5-flash:generateContent \
  -H "Content-Type: application/json" \
  -d '{
    "contents": [{"role": "user", "parts": [{"text": "Classify this ticket"}]}]
  }'
```

## Testing

```bash
go test ./...
```
