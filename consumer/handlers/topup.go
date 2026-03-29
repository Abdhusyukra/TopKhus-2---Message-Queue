/*
 * High-Performance Mobile Counter System - Top-up Handler
 * Author: Mutiara Febrianti Rukmana
 * NIM: 2311081026
 * Date: March 30, 2026
 * Description: Processes top-up events (logs success for MVP).
 */

package handlers

import (
	"fmt"
	"log/slog"

	"notification_consumer/domain"
)

func TopUpHandler(event domain.TopUpEvent) error {
	slog.Info("Transaction Successful",
		"transaction_id", event.TransactionID,
		"phone", event.Phone,
		"amount", event.Amount)
	fmt.Printf("✅ Top-up successful for %s: Rp %.0f\n", event.Phone, event.Amount)
	return nil
}
