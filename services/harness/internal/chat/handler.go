// Package chat implements the /v1/chat HTTP endpoint that translates a Vercel
// AI SDK request into a streaming Anthropic Messages call and writes the
// result back as a UI Message Stream.
package chat

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/google/uuid"

	"github.com/zoenetic/harness/internal/capture"
	"github.com/zoenetic/harness/internal/config"
	"github.com/zoenetic/harness/internal/storage"
	"github.com/zoenetic/harness/internal/uistream"
)

// Handler serves POST /v1/chat.
type Handler struct {
	cfg      *config.Config
	store    *storage.Store
	capture  *capture.Writer
	logger   *slog.Logger
	upstream anthropic.Client
}

// New constructs a Handler. The Anthropic API key must be set on cfg.
func New(cfg *config.Config, store *storage.Store, cap *capture.Writer, logger *slog.Logger) *Handler {
	return &Handler{
		cfg:      cfg,
		store:    store,
		capture:  cap,
		logger:   logger,
		upstream: anthropic.NewClient(option.WithAPIKey(cfg.AnthropicKey)),
	}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	bodyBytes, err := io.ReadAll(io.LimitReader(r.Body, 8<<20))
	if err != nil {
		http.Error(w, "read body: "+err.Error(), http.StatusBadRequest)
		return
	}

	var req Request
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if len(req.Messages) == 0 {
		http.Error(w, "messages required", http.StatusBadRequest)
		return
	}

	conversationID := req.ID
	if conversationID == "" {
		conversationID = uuid.NewString()
	}
	requestID := uuid.NewString()
	startedAt := time.Now().UTC()

	ctx := r.Context()
	if err := h.persistRequest(ctx, conversationID, requestID, bodyBytes, req); err != nil {
		h.logger.Error("persist request failed", "err", err, "request_id", requestID)
	}

	stream, err := uistream.NewWriter(w)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	assistantMsgID := uuid.NewString()
	textBlockID := uuid.NewString()

	h.logger.Info("chat begin",
		"conversation_id", conversationID,
		"request_id", requestID,
		"messages", len(req.Messages),
		"model", h.cfg.AnthropicModel,
	)

	content, stopReason, inputTokens, outputTokens, rawResp, err := h.streamUpstream(
		ctx, stream, req, assistantMsgID, textBlockID,
	)

	finishedAt := time.Now().UTC()

	env := capture.Envelope{
		ConversationID: conversationID,
		RequestID:      requestID,
		ResponseID:     assistantMsgID,
		StartedAt:      startedAt,
		FinishedAt:     finishedAt,
		Model:          h.cfg.AnthropicModel,
		SystemPrompt:   h.cfg.SystemPrompt,
		Request:        json.RawMessage(bodyBytes),
		StopReason:     stopReason,
		InputTokens:    inputTokens,
		OutputTokens:   outputTokens,
	}
	if rawResp != nil {
		env.Response = rawResp
	}
	if err != nil {
		env.Error = err.Error()
		_ = stream.Error(err.Error())
		h.logger.Error("chat upstream error", "err", err, "request_id", requestID)
	}

	if path, werr := h.capture.Write(env); werr != nil {
		h.logger.Error("write capture failed", "err", werr, "request_id", requestID)
	} else {
		h.logger.Debug("wrote capture", "path", path)
	}

	if err == nil {
		pos, perr := h.store.NextMessagePosition(ctx, conversationID)
		if perr != nil {
			h.logger.Error("position lookup", "err", perr)
		}
		respRaw := rawResp
		if respRaw == nil {
			respRaw = json.RawMessage(`{}`)
		}
		if perr := h.store.RecordResponse(ctx, storage.RecordedResponse{
			ResponseID:     uuid.NewString(),
			RequestID:      requestID,
			ConversationID: conversationID,
			AssistantMsgID: assistantMsgID,
			Content:        content,
			StopReason:     stopReason,
			InputTokens:    inputTokens,
			OutputTokens:   outputTokens,
			RawJSON:        string(respRaw),
			Position:       pos,
		}); perr != nil {
			h.logger.Error("persist response failed", "err", perr)
		}
	}

	_ = stream.Done()

	h.logger.Info("chat end",
		"request_id", requestID,
		"chars", len(content),
		"input_tokens", inputTokens,
		"output_tokens", outputTokens,
		"stop_reason", stopReason,
		"duration_ms", finishedAt.Sub(startedAt).Milliseconds(),
	)
}

func (h *Handler) persistRequest(ctx context.Context, convID, reqID string, raw []byte, req Request) error {
	pos, err := h.store.NextMessagePosition(ctx, convID)
	if err != nil {
		return err
	}
	msgs := make([]storage.Message, 0, len(req.Messages))
	for i, m := range req.Messages {
		id := m.ID
		if id == "" {
			id = uuid.NewString()
		}
		partsJSON, _ := json.Marshal(m.Parts)
		msgs = append(msgs, storage.Message{
			ID:        id,
			Role:      m.Role,
			Content:   m.TextContent(),
			PartsJSON: string(partsJSON),
			Position:  pos + i,
		})
	}
	return h.store.RecordRequest(ctx, storage.RecordedRequest{
		RequestID:      reqID,
		ConversationID: convID,
		Model:          h.cfg.AnthropicModel,
		SystemPrompt:   h.cfg.SystemPrompt,
		RawJSON:        string(raw),
		Messages:       msgs,
	})
}

func (h *Handler) streamUpstream(
	ctx context.Context,
	stream *uistream.Writer,
	req Request,
	assistantMsgID, textBlockID string,
) (content, stopReason string, inputTokens, outputTokens int, rawResponse json.RawMessage, err error) {
	if h.cfg.AnthropicKey == "" {
		return "", "", 0, 0, nil, errors.New("ANTHROPIC_API_KEY is not set")
	}

	messages := toAnthropicMessages(req.Messages)
	if len(messages) == 0 {
		return "", "", 0, 0, nil, errors.New("no convertible messages in request")
	}

	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(h.cfg.AnthropicModel),
		MaxTokens: int64(h.cfg.MaxTokens),
		Messages:  messages,
	}
	if h.cfg.SystemPrompt != "" {
		params.System = []anthropic.TextBlockParam{{Text: h.cfg.SystemPrompt}}
	}

	if err := stream.Start(assistantMsgID); err != nil {
		return "", "", 0, 0, nil, err
	}
	if err := stream.StartStep(); err != nil {
		return "", "", 0, 0, nil, err
	}
	if err := stream.TextStart(textBlockID); err != nil {
		return "", "", 0, 0, nil, err
	}

	upstream := h.upstream.Messages.NewStreaming(ctx, params)
	var builder strings.Builder
	var finalMessage anthropic.Message

	for upstream.Next() {
		event := upstream.Current()
		if err := finalMessage.Accumulate(event); err != nil {
			h.logger.Warn("accumulate event", "err", err)
		}

		switch event.Type {
		case "content_block_delta":
			if event.Delta.Type == "text_delta" && event.Delta.Text != "" {
				builder.WriteString(event.Delta.Text)
				if werr := stream.TextDelta(textBlockID, event.Delta.Text); werr != nil {
					return builder.String(), stopReason, inputTokens, outputTokens, nil, werr
				}
			}
		}
	}

	if err := upstream.Err(); err != nil {
		return builder.String(), stopReason, inputTokens, outputTokens, nil, err
	}

	stopReason = string(finalMessage.StopReason)
	inputTokens = int(finalMessage.Usage.InputTokens)
	outputTokens = int(finalMessage.Usage.OutputTokens)

	if rawResp, jerr := json.Marshal(finalMessage); jerr == nil {
		rawResponse = rawResp
	}

	if err := stream.TextEnd(textBlockID); err != nil {
		return builder.String(), stopReason, inputTokens, outputTokens, rawResponse, err
	}
	if err := stream.FinishStep(); err != nil {
		return builder.String(), stopReason, inputTokens, outputTokens, rawResponse, err
	}
	if err := stream.Finish(); err != nil {
		return builder.String(), stopReason, inputTokens, outputTokens, rawResponse, err
	}

	return builder.String(), stopReason, inputTokens, outputTokens, rawResponse, nil
}

func toAnthropicMessages(in []UIMessage) []anthropic.MessageParam {
	out := make([]anthropic.MessageParam, 0, len(in))
	for _, m := range in {
		text := m.TextContent()
		if text == "" {
			continue
		}
		switch m.Role {
		case "user":
			out = append(out, anthropic.NewUserMessage(anthropic.NewTextBlock(text)))
		case "assistant":
			out = append(out, anthropic.NewAssistantMessage(anthropic.NewTextBlock(text)))
		}
	}
	return out
}
