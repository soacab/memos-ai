package store

import (
	"encoding/json"

	"google.golang.org/protobuf/encoding/protojson"

	aiplugin "github.com/usememos/memos/plugin/ai"
	storepb "github.com/usememos/memos/proto/gen/store"
)

// payloadWithAI is a helper struct for JSON merge of proto payload + AI data.
type payloadWithAI struct {
	AI *aiplugin.AiPayload `json:"ai,omitempty"`
}

// MarshalMemoPayload serializes a MemoPayload and optional AiPayload into JSON.
// It first marshals the proto payload, then merges the AI field.
func MarshalMemoPayload(payload *storepb.MemoPayload, aiPayload *aiplugin.AiPayload) (string, error) {
	if payload == nil && aiPayload == nil {
		return "{}", nil
	}

	var base map[string]json.RawMessage
	if payload != nil {
		protoBytes, err := protojson.Marshal(payload)
		if err != nil {
			return "", err
		}
		if err := json.Unmarshal(protoBytes, &base); err != nil {
			return "", err
		}
	} else {
		base = make(map[string]json.RawMessage)
	}

	if aiPayload != nil {
		aiBytes, err := json.Marshal(aiPayload)
		if err != nil {
			return "", err
		}
		base["ai"] = aiBytes
	}

	result, err := json.Marshal(base)
	if err != nil {
		return "", err
	}
	return string(result), nil
}

// UnmarshalMemoPayload deserializes JSON into a MemoPayload and optional AiPayload.
// It extracts the "ai" field separately, then unmarshals the rest with protojson.
func UnmarshalMemoPayload(data []byte) (*storepb.MemoPayload, *aiplugin.AiPayload, error) {
	if len(data) == 0 {
		return &storepb.MemoPayload{}, nil, nil
	}

	// Extract AI payload from the raw JSON.
	var wrapper payloadWithAI
	// Ignore errors here — the AI field may not exist.
	_ = json.Unmarshal(data, &wrapper)

	// Unmarshal the proto payload (DiscardUnknown will skip the "ai" field).
	payload := &storepb.MemoPayload{}
	unmarshaler := protojson.UnmarshalOptions{
		AllowPartial:   true,
		DiscardUnknown: true,
	}
	if err := unmarshaler.Unmarshal(data, payload); err != nil {
		return nil, nil, err
	}

	return payload, wrapper.AI, nil
}
