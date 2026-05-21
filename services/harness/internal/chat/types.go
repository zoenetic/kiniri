package chat

import "encoding/json"

// UIPart matches the `parts` array on a Vercel AI SDK UI message. Only the
// `text` variant is consumed here; other variants are preserved in raw form so
// they survive round-tripping into the corpus.
type UIPart struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
}

// UIMessage is one entry in the `messages` array of an incoming chat request.
type UIMessage struct {
	ID      string          `json:"id"`
	Role    string          `json:"role"`
	Parts   []UIPart        `json:"parts,omitempty"`
	Content json.RawMessage `json:"content,omitempty"`
}

// Request is the body POSTed by the web app's useChat hook.
type Request struct {
	ID       string      `json:"id"`
	Messages []UIMessage `json:"messages"`
	Trigger  string      `json:"trigger,omitempty"`
}

// TextContent flattens a message's parts into a single plain-text string. The
// Anthropic Messages API accepts structured content too, but our UI today only
// exchanges text and this keeps the corpus easy to grep.
func (m UIMessage) TextContent() string {
	out := ""
	for _, p := range m.Parts {
		if p.Type == "text" {
			out += p.Text
		}
	}
	if out == "" && len(m.Content) > 0 {
		var s string
		if err := json.Unmarshal(m.Content, &s); err == nil {
			return s
		}
	}
	return out
}
