package models

import (
	"encoding/json"
)

type Signal struct {
	ID        uint64          `json:"id"`
	Type      string          `json:"type"`
	Address   string          `json:"address"`
	Timestamp uint64          `json:"timestamp"`
	Signature []byte          `json:"signature"`
	Payload   json.RawMessage `json:"payload"`
}
