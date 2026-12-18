# Database Tables

## Identity & Settings
- `users` — user accounts (`id`, `email`, `password_hash`, `full_name`, `role`, `is_verified`, `created_at`, `updated_at`)
- `user_settings` — 1-to-1 user preferences (`user_id`, `preferred_currency`, `preferred_language`, `timezone`, `marketing_emails`, `booking_alerts`, `extra_prefs`, `updated_at`)
- `refresh_tokens` — rotating JWT refresh tokens (`id`, `user_id`, `token_hash`, `expires_at`, `revoked_at`, `created_at`)

## Organizations (Multi-Tenancy & RBAC)
- `organizations` — property management companies or personal host orgs (`id`, `name`, `slug`, `payout_account_id`, `created_at`, `updated_at`)
- `organization_members` — org membership & roles (`organization_id`, `user_id`, `role`, `joined_at`)

## Listings & Availability
- `listings` — properties owned by an organization (`id`, `organization_id`, `title`, `description`, `property_type`, `max_guests`, `base_price_cents`, `currency`, `location`, `status`, `created_at`, `updated_at`)
- `listing_photos` — ordered property photos (`id`, `listing_id`, `url`, `sort_order`, `created_at`)
- `amenities` — master list of amenities (`id`, `name`, `category`)
- `listing_amenities` — many-to-many join (`listing_id`, `amenity_id`)
- `calendar_blocks` — host-blocked dates & custom daily pricing (`id`, `listing_id`, `date`, `is_available`, `custom_price_cents`)

## Bookings
- `bookings` — reservations with `DATERANGE` + `EXCLUDE USING gist` double-booking guard (`id`, `listing_id`, `guest_id`, `date_range`, `guests_count`, `total_price_cents`, `currency`, `status`, `idempotency_key`, `created_at`, `updated_at`)

## Payments & Ledger
- `payments` — guest payment intents/charges (`id`, `booking_id`, `amount_cents`, `currency`, `status`, `provider_ref`, `idempotency_key`, `created_at`)
- `payouts` — scheduled/paid host payouts to organizations (`id`, `organization_id`, `booking_id`, `amount_cents`, `currency`, `status`, `scheduled_at`, `paid_at`)
- `ledger_entries` — double-entry accounting log (`id`, `account_id`, `reference_id`, `type`, `amount_cents`, `currency`, `created_at`)

## Social
- `reviews` — bidirectional guest/host reviews (`id`, `booking_id`, `author_id`, `target_id`, `rating`, `comment`, `created_at`)
- `conversations` — guest-to-organization chat threads (`id`, `listing_id`, `guest_id`, `organization_id`, `created_at`)
- `messages` — individual messages in a conversation (`id`, `conversation_id`, `sender_id`, `body`, `read_at`, `created_at`)

## Cross-Cutting / Infra
- `reports` — trust & safety moderation reports (`id`, `reporter_id`, `entity_type`, `entity_id`, `reason`, `details`, `status`, `reviewed_by`, `created_at`, `updated_at`)
- `idempotency_keys` — atomic request deduplication (`key`, `user_id`, `request_path`, `request_hash`, `status_code`, `response_body`, `created_at`, `expires_at`)
- `audit_logs` — immutable action history (`id`, `actor_id`, `organization_id`, `action`, `entity_type`, `entity_id`, `old_values`, `new_values`, `ip_address`, `created_at`)
