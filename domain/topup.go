/*
 * High-Performance Mobile Counter System - Domain Layer
 * Author: Mutiara Febrianti Rukmana
 * NIM: 2311081026
 * Date: March 30, 2026
 * Description: Shared entities for top-up transactions (JSON serializable).
 */

// Package domain defines shared structs and interfaces.
package domain

import "time"

// TopUpRequest - API input for top-up.
type TopUpRequest struct {
	Phone  string  `json:"phone" validate:"required"`
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

// TopUpEvent - RabbitMQ payload for topup_queue.
type TopUpEvent struct {
	TransactionID string    `json:"transaction_id"`
	Phone         string    `json:"phone"`
	Amount        float64   `json:"amount"`
	Timestamp     time.Time `json:"timestamp"`
}

// TopUpResult - Handler output (for future).
type TopUpResult struct {
	Status string `json:"status"`
}
