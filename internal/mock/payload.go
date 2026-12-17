package mock

import (
	"encoding/json"
	"math/rand/v2"
)

// Categories is the fixed set of 5 static categories used in mock responses.
var Categories = [5]string{
	"billing",
	"technical",
	"account",
	"feedback",
	"general",
}

// Texts is the fixed set of 5 static texts used in mock responses.
var Texts = [5]string{
	"Your request has been processed and routed to the appropriate queue.",
	"We reviewed the provided details and confirmed everything is operating normally.",
	"Please check your account settings to verify the updated configuration.",
	"Thank you for sharing your input; it has been logged for follow-up.",
	"No further action is required on your part at this time.",
}

// Payload represents the structured JSON content returned inside each LLM response.
type Payload struct {
	Category string `json:"category"`
	Text     string `json:"text"`
}

// Generator produces randomized Payloads from the static Categories and Texts.
type Generator struct {
	intN func(int) int
}

// NewGenerator creates a Generator backed by math/rand/v2.
func NewGenerator() *Generator {
	return &Generator{intN: rand.IntN}
}

// Next returns a Payload with a randomly selected category and text.
func (g *Generator) Next() Payload {
	intN := rand.IntN
	if g != nil && g.intN != nil {
		intN = g.intN
	}
	return Payload{
		Category: Categories[intN(len(Categories))],
		Text:     Texts[intN(len(Texts))],
	}
}

// NextJSON returns a randomly generated Payload serialized as a JSON string.
func (g *Generator) NextJSON() (string, error) {
	b, err := json.Marshal(g.Next())
	if err != nil {
		return "", err
	}
	return string(b), nil
}
