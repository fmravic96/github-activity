package github

import "encoding/json"

// Event represents a single GitHub event (partial, for filtering and output)
type Event struct {
	ID    string `json:"id"`
	Type  string `json:"type"`
	Actor struct {
		Login string `json:"login"`
	} `json:"actor"`
	Repo struct {
		Name string `json:"name"`
	} `json:"repo"`
	CreatedAt  string          `json:"created_at"`
	RawPayload json.RawMessage `json:"payload"`
}
