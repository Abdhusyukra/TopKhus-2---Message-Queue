/*
 * High-Performance Mobile Counter System - TopUp Service
 * Author: Mutiara Febrianti Rukmana
 * NIM: 2311081026
 * Date: March 30, 2026
 * Description: Business logic layer.
 */

package service

import (
	"fmt"
	"log/slog"
	"time"

	"notification_consumer/domain"
	"notification_consumer/pkg/rabbitmq"
)

type TopUpService struct {
	rabbit *rabbitmq.ConnManager
}

func NewTopUpService(rabbit *rabbitmq.ConnManager) *TopUpService {
	return &TopUpService{rabbit: rabbit}
}

func (s *TopUpService) ProcessTopUp(req domain.TopUpRequest) (domain.TopUpEvent, error) {
	event := domain.TopUpEvent{
		TransactionID: fmt.Sprintf("txn_%d", time.Now().UnixNano()),
		Phone:         req.Phone,
		Amount:        req.Amount,
		Timestamp:     time.Now(),
	}

	err := s.rabbit.PublishEvent("counter.topup", event)
	if err != nil {
		slog.Error("Publish failed", "err", err)
		return event, err
	}

	slog.Info("Top-up published", "txn", event.TransactionID)
	return event, nil
}
