package database

import (
	"encoding/json"
	"time"
)

type IdempotencyKey struct {
	Key          string          `json:"key"`
	UserID       string          `json:"user_id"`
	RequestPath  string          `json:"request_path"`
	RequestHash  string          `json:"request_hash"`
	StatusCode   int             `json:"status_code"`
	ResponseBody json.RawMessage `json:"response_body"`
	CreatedAt    time.Time       `json:"created_at"`
	ExpiresAt    time.Time       `json:"expires_at"`
}
