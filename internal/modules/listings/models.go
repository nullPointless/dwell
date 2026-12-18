package listings

import "time"

type ListingStatus string

const (
	ListingStatusDraft     ListingStatus = "draft"
	ListingStatusPublished ListingStatus = "published"
	ListingStatusPaused    ListingStatus = "paused"
)

type Listing struct {
	ID             string        `json:"id"`
	OrganizationID string        `json:"organization_id"`
	Title          string        `json:"title"`
	Description    string        `json:"description"`
	PropertyType   string        `json:"property_type"`
	MaxGuests      int           `json:"max_guests"`
	BasePriceCents int64         `json:"base_price_cents"`
	Currency       string        `json:"currency"`
	Latitude       float64       `json:"latitude"`
	Longitude      float64       `json:"longitude"`
	Status         ListingStatus `json:"status"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

type ListingPhoto struct {
	ID        string    `json:"id"`
	ListingID string    `json:"listing_id"`
	URL       string    `json:"url"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

type Amenity struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type CalendarBlock struct {
	ID               string    `json:"id"`
	ListingID        string    `json:"listing_id"`
	Date             time.Time `json:"date"`
	IsAvailable      bool      `json:"is_available"`
	CustomPriceCents *int64    `json:"custom_price_cents,omitempty"`
}
