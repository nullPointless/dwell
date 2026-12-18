package identity

import (
	"encoding/json"
	"time"
)

type UserRole string

const (
	RoleGuest UserRole = "guest"
	RoleAdmin UserRole = "admin"
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	FullName     string    `json:"full_name"`
	Role         UserRole  `json:"role"`
	IsVerified   bool      `json:"is_verified"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type UserSettings struct {
	UserID            string          `json:"user_id"`
	PreferredCurrency string          `json:"preferred_currency"`
	PreferredLanguage string          `json:"preferred_language"`
	Timezone          string          `json:"timezone"`
	MarketingEmails   bool            `json:"marketing_emails"`
	BookingAlerts     bool            `json:"booking_alerts"`
	ExtraPrefs        json.RawMessage `json:"extra_prefs,omitempty"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type RefreshToken struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
