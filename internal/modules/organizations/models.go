package organizations

import "time"

type OrgRole string

const (
	OrgRoleOwner   OrgRole = "owner"
	OrgRoleManager OrgRole = "manager"
	OrgRoleSupport OrgRole = "support"
)

type Organization struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Slug            string    `json:"slug"`
	PayoutAccountID *string   `json:"payout_account_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type OrganizationMember struct {
	OrganizationID string    `json:"organization_id"`
	UserID         string    `json:"user_id"`
	Role           OrgRole   `json:"role"`
	JoinedAt       time.Time `json:"joined_at"`
}
