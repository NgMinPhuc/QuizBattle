// envelope.go defines the wire message envelope published to clients.
package domain

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"
)

// EnvelopeVersion is the wire format version of messages published by the gateway.
const EnvelopeVersion = 1

// Envelope is the standard realtime message format described in docs/technical/realtime.md.
type Envelope struct {
	V    int             `json:"v"`    // wire format version
	App  string          `json:"app"`  // authenticated calling app ID
	Type string          `json:"type"` // event type name, e.g. "question.opened"
	ID   string          `json:"id"`   // caller-supplied idempotency / message ID
	TS   int64           `json:"ts"`   // event timestamp in Unix milliseconds
	Data json.RawMessage `json:"data"` // opaque JSON object payload from caller
}

// NewEnvelope validates the message fields and builds an Envelope.
// dataJSON must be a valid JSON object and is preserved unchanged.
func NewEnvelope(appID, eventType, id string, sentAt time.Time, dataJSON []byte) (Envelope, error) {
	// Validate required envelope metadata; wrap ErrInvalidArgument so delivery maps it to InvalidArgument.
	if appID == "" {
		return Envelope{}, fmt.Errorf("%w: app id is required", ErrInvalidArgument)
	}
	if id == "" {
		return Envelope{}, fmt.Errorf("%w: id is required", ErrInvalidArgument)
	}
	if eventType == "" {
		return Envelope{}, fmt.Errorf("%w: type is required", ErrInvalidArgument)
	}
	if sentAt.IsZero() {
		return Envelope{}, fmt.Errorf("%w: sent_at is required", ErrInvalidArgument)
	}

	// Trim whitespace and require a valid JSON object ('{...}') without re-encoding payload bytes.
	trimmed := bytes.TrimSpace(dataJSON)
	if len(trimmed) == 0 || trimmed[0] != '{' || !json.Valid(trimmed) {
		return Envelope{}, fmt.Errorf("%w: data_json must be a JSON object", ErrInvalidArgument)
	}

	// Stamp the envelope version and convert sentAt to Unix milliseconds for JS/web clients.
	return Envelope{
		V:    EnvelopeVersion,
		App:  appID,
		Type: eventType,
		ID:   id,
		TS:   sentAt.UnixMilli(),
		Data: json.RawMessage(trimmed),
	}, nil
}
