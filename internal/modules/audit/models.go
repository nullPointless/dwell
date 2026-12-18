package audit

import (
	"encoding/json"
	"time"
)

type AuditLog struct {
	ID             string          `json:"id"`
	ActorID        string          `json:"actor_id"`
	OrganizationID *string         `json:"organization_id,omitempty"`
	Action         string          `json:"action"`
	EntityType     string          `json:"entity_type"`
	EntityID       string          `json:"entity_id"`
	OldValues      json.RawMessage `json:"old_values,omitempty"`
	NewValues      json.RawMessage `json:"new_values,omitempty"`
	IPAddress      string          `json:"ip_address"`
	CreatedAt      time.Time       `json:"created_at"`
}
