# Dwell API Reference

Base URL: `/api/v1`

## Health
| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | Public | Service health check |

## Identity & Settings
| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/auth/register` | Public | Register a new user |
| `POST` | `/api/v1/auth/login` | Public | Login and issue access + refresh tokens |
| `POST` | `/api/v1/auth/refresh` | Public | Rotate refresh token |
| `POST` | `/api/v1/auth/logout` | Bearer | Revoke refresh token |
| `GET` | `/api/v1/users/me` | Bearer | Get current user profile |
| `PATCH` | `/api/v1/users/me` | Bearer | Update current user profile |
| `GET` | `/api/v1/users/me/settings` | Bearer | Get user settings |
| `PUT` | `/api/v1/users/me/settings` | Bearer | Update user settings |

## Organizations (Multi-Tenancy & RBAC)
| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/organizations` | Bearer | Create an organization |
| `GET` | `/api/v1/organizations` | Bearer | List user's organizations |
| `GET` | `/api/v1/organizations/{orgId}` | Org Member | Get organization details |
| `PATCH` | `/api/v1/organizations/{orgId}` | Org Owner/Manager | Update organization |
| `GET` | `/api/v1/organizations/{orgId}/members` | Org Member | List organization members |
| `POST` | `/api/v1/organizations/{orgId}/members` | Org Owner | Add member with role |
| `PATCH` | `/api/v1/organizations/{orgId}/members/{userId}` | Org Owner | Update member role |
| `DELETE` | `/api/v1/organizations/{orgId}/members/{userId}` | Org Owner | Remove member |

## Listings & Availability
| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/organizations/{orgId}/listings` | Org Owner/Manager | Create listing |
| `GET` | `/api/v1/listings/{listingId}` | Public | Get listing details |
| `PATCH` | `/api/v1/listings/{listingId}` | Org Owner/Manager | Update listing |
| `DELETE` | `/api/v1/listings/{listingId}` | Org Owner | Delete listing |
| `POST` | `/api/v1/listings/{listingId}/photos` | Org Owner/Manager | Upload listing photo |
| `DELETE` | `/api/v1/listings/{listingId}/photos/{photoId}` | Org Owner/Manager | Delete listing photo |
| `GET` | `/api/v1/listings/{listingId}/calendar` | Public | Get availability & pricing |
| `PUT` | `/api/v1/listings/{listingId}/calendar` | Org Owner/Manager | Update blocked dates / custom pricing |

## Search
| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/search/listings` | Public | Geo-spatial & availability search |
| `GET` | `/api/v1/amenities` | Public | List available amenities |

## Bookings
| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/bookings` | Bearer + `Idempotency-Key` | Create a booking |
| `GET` | `/api/v1/bookings` | Bearer | List user's bookings |
| `GET` | `/api/v1/bookings/{bookingId}` | Bearer | Get booking details |
| `POST` | `/api/v1/bookings/{bookingId}/cancel` | Bearer | Cancel a booking |

## Payments & Ledger
| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/bookings/{bookingId}/pay` | Bearer + `Idempotency-Key` | Create payment intent |
| `POST` | `/api/v1/payments/webhook` | Provider Signature | Handle payment provider webhooks |
| `GET` | `/api/v1/organizations/{orgId}/payouts` | Org Owner/Manager | List organization payouts |
| `GET` | `/api/v1/organizations/{orgId}/ledger` | Org Owner/Manager | View organization ledger entries |

## Reviews
| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/bookings/{bookingId}/reviews` | Bearer | Submit a review for a completed booking |
| `GET` | `/api/v1/listings/{listingId}/reviews` | Public | List reviews for a listing |

## Messaging
| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/conversations` | Bearer | Start a conversation |
| `GET` | `/api/v1/conversations` | Bearer | List user's conversations |
| `GET` | `/api/v1/conversations/{conversationId}/messages` | Participant | Get messages in a conversation |
| `POST` | `/api/v1/conversations/{conversationId}/messages` | Participant | Send a message |

## Reports & Audit
| Method | Endpoint | Auth | Description |
| :--- | :--- | :--- | :--- |
| `POST` | `/api/v1/reports` | Bearer | Report a listing, review, user, or message |
| `GET` | `/api/v1/reports` | Admin | List moderation reports |
| `PATCH` | `/api/v1/reports/{reportId}` | Admin | Update report status |
| `GET` | `/api/v1/organizations/{orgId}/audit-logs` | Org Owner | View organization audit logs |
