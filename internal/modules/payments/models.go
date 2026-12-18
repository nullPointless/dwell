package payments

import "time"

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusSucceeded PaymentStatus = "succeeded"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
)

type PayoutStatus string

const (
	PayoutStatusScheduled PayoutStatus = "scheduled"
	PayoutStatusPaid      PayoutStatus = "paid"
	PayoutStatusFailed    PayoutStatus = "failed"
)

type LedgerEntryType string

const (
	LedgerDebit  LedgerEntryType = "debit"
	LedgerCredit LedgerEntryType = "credit"
)

type Payment struct {
	ID             string        `json:"id"`
	BookingID      string        `json:"booking_id"`
	AmountCents    int64         `json:"amount_cents"`
	Currency       string        `json:"currency"`
	Status         PaymentStatus `json:"status"`
	ProviderRef    string        `json:"provider_ref"`
	IdempotencyKey string        `json:"idempotency_key"`
	CreatedAt      time.Time     `json:"created_at"`
}

type Payout struct {
	ID             string       `json:"id"`
	OrganizationID string       `json:"organization_id"`
	BookingID      string       `json:"booking_id"`
	AmountCents    int64        `json:"amount_cents"`
	Currency       string       `json:"currency"`
	Status         PayoutStatus `json:"status"`
	ScheduledAt    time.Time    `json:"scheduled_at"`
	PaidAt         *time.Time   `json:"paid_at,omitempty"`
}

type LedgerEntry struct {
	ID          string          `json:"id"`
	AccountID   string          `json:"account_id"`
	ReferenceID string          `json:"reference_id"`
	Type        LedgerEntryType `json:"type"`
	AmountCents int64           `json:"amount_cents"`
	Currency    string          `json:"currency"`
	CreatedAt   time.Time       `json:"created_at"`
}
