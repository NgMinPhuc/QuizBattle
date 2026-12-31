// chat.go defines publish permissions and client chat message validation.
package domain

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// EventTypeChatMessage is the envelope event type for browser-published chat messages.
	EventTypeChatMessage = "chat.message"
	// MaxChatTextLen limits chat message length in Unicode runes to prevent abuse.
	MaxChatTextLen = 500
	// MaxDisplayNameLen caps display names stored with publish permissions.
	MaxDisplayNameLen = 100
)

// PublishRight is the per-user, per-channel publish permission stored in Redis.
type PublishRight struct {
	CanPublish  bool   `json:"can_publish"`
	DisplayName string `json:"display_name"`
}

// ChatMessageData is the validated payload placed inside a chat.message envelope.
type ChatMessageData struct {
	UserID      string `json:"user_id"`
	DisplayName string `json:"display_name"`
	Text        string `json:"text"`
}

// clientChatInput accepts only the text field from untrusted browser payloads.
type clientChatInput struct {
	Text string `json:"text"`
}

// ParseChatText extracts and validates the text field from a client publish payload.
// Any user_id or display_name sent by the browser is ignored.
func ParseChatText(raw json.RawMessage) (string, error) {
	var in clientChatInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return "", fmt.Errorf("%w: invalid chat payload", ErrInvalidArgument)
	}
	text := strings.TrimSpace(in.Text)
	if text == "" {
		return "", fmt.Errorf("%w: chat text is required", ErrInvalidArgument)
	}
	if utf8.RuneCountInString(text) > MaxChatTextLen {
		return "", fmt.Errorf("%w: chat text exceeds %d characters", ErrInvalidArgument, MaxChatTextLen)
	}
	return text, nil
}

// NewChatEnvelope builds a standard v1 envelope for a validated chat message.
func NewChatEnvelope(appID, msgID string, now time.Time, userID, displayName, text string) (Envelope, error) {
	data, err := json.Marshal(ChatMessageData{
		UserID:      userID,
		DisplayName: displayName,
		Text:        text,
	})
	if err != nil {
		return Envelope{}, fmt.Errorf("encode chat data: %w", err)
	}
	return NewEnvelope(appID, EventTypeChatMessage, msgID, now, data)
}
