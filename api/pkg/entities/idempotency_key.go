package entities

import (
	"time"
)

// IdempotencyKey stores the response of a request so that a retried request with the same key is not processed twice
type IdempotencyKey struct {
	// ID is the hash of the user ID, the project ID, the endpoint and the key sent in the Idempotency-Key header
	ID           string    `json:"id" gorm:"primaryKey;type:string;"`
	UserID       UserID    `json:"user_id" gorm:"index:idx_idempotency_keys__user_id"`
	RequestHash  string    `json:"request_hash"`
	StatusCode   int       `json:"status_code"`
	ResponseBody []byte    `json:"response_body"`
	Completed    bool      `json:"completed"`
	ExpiresAt    time.Time `json:"expires_at" gorm:"index:idx_idempotency_keys__expires_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
