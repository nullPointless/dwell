package reports

import "time"

type ReportEntityType string

const (
	ReportEntityListing ReportEntityType = "listing"
	ReportEntityReview  ReportEntityType = "review"
	ReportEntityUser    ReportEntityType = "user"
	ReportEntityMessage ReportEntityType = "message"
)

type ReportStatus string

const (
	ReportStatusOpen      ReportStatus = "open"
	ReportStatusReviewing ReportStatus = "reviewing"
	ReportStatusResolved  ReportStatus = "resolved"
	ReportStatusDismissed ReportStatus = "dismissed"
)

type Report struct {
	ID         string           `json:"id"`
	ReporterID string           `json:"reporter_id"`
	EntityType ReportEntityType `json:"entity_type"`
	EntityID   string           `json:"entity_id"`
	Reason     string           `json:"reason"`
	Details    string           `json:"details"`
	Status     ReportStatus     `json:"status"`
	ReviewedBy *string          `json:"reviewed_by,omitempty"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
}
