// Package uistream implements the Vercel AI SDK UI Message Stream protocol on
// the server side. Events are written as Server-Sent Events with a single
// `data:` line per event, JSON encoded, terminated by `data: [DONE]`.
//
// See: https://ai-sdk.dev/docs/ai-sdk-ui/stream-protocol
package uistream

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Writer streams UI message events to an HTTP client.
type Writer struct {
	w       http.ResponseWriter
	flusher http.Flusher
}

// NewWriter prepares the response headers and returns a Writer. It returns an
// error if the underlying ResponseWriter does not support flushing.
func NewWriter(w http.ResponseWriter) (*Writer, error) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		return nil, fmt.Errorf("response writer does not support flushing")
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-cache, no-transform")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	h.Set("x-vercel-ai-ui-message-stream", "v1")
	return &Writer{w: w, flusher: flusher}, nil
}

func (s *Writer) send(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(s.w, "data: %s\n\n", b); err != nil {
		return err
	}
	s.flusher.Flush()
	return nil
}

// Start emits the `start` event with the assistant message id.
func (s *Writer) Start(messageID string) error {
	return s.send(map[string]any{"type": "start", "messageId": messageID})
}

// StartStep emits a `start-step` event.
func (s *Writer) StartStep() error {
	return s.send(map[string]any{"type": "start-step"})
}

// TextStart begins a text block with the given id.
func (s *Writer) TextStart(id string) error {
	return s.send(map[string]any{"type": "text-start", "id": id})
}

// TextDelta emits a chunk of streamed text for the given block id.
func (s *Writer) TextDelta(id, delta string) error {
	return s.send(map[string]any{"type": "text-delta", "id": id, "delta": delta})
}

// TextEnd closes a text block.
func (s *Writer) TextEnd(id string) error {
	return s.send(map[string]any{"type": "text-end", "id": id})
}

// FinishStep emits the `finish-step` event.
func (s *Writer) FinishStep() error {
	return s.send(map[string]any{"type": "finish-step"})
}

// Finish emits the `finish` event.
func (s *Writer) Finish() error {
	return s.send(map[string]any{"type": "finish"})
}

// Error emits an error event the client can surface to the user.
func (s *Writer) Error(message string) error {
	return s.send(map[string]any{"type": "error", "errorText": message})
}

// Done writes the SSE termination sentinel.
func (s *Writer) Done() error {
	if _, err := fmt.Fprint(s.w, "data: [DONE]\n\n"); err != nil {
		return err
	}
	s.flusher.Flush()
	return nil
}
