/*
 * High-Performance Mobile Counter System - Consumer Dispatcher
 * Author: Mutiara Febrianti Rukmana
 * NIM: 2311081026
 * Date: March 30, 2026
 * Description: Routes messages to modular handlers using map (per agent-rules, workflows).
 * Why: Switch-case/map for extensibility over if-else chain.
 */

package consumer

import (
	"encoding/json"
	"log/slog"

	"notification_consumer/domain"
)

// HandlerFunc - Signature for handlers.
type HandlerFunc func(domain.TopUpEvent) error

// Dispatcher - Router for routing keys.
type Dispatcher struct {
	handlers map[string]HandlerFunc
}

// NewDispatcher creates dispatcher.
func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		handlers: make(map[string]HandlerFunc),
	}
}

// Register handler for routing key.
func (d *Dispatcher) Register(key string, h HandlerFunc) {
	d.handlers[key] = h
}

// Route message to handler.
func (d *Dispatcher) Route(routingKey string, body []byte) error {
	h, ok := d.handlers[routingKey]
	if !ok {
		slog.Warn("No handler for key", "key", routingKey)
		return nil
	}

	var event domain.TopUpEvent
	if err := json.Unmarshal(body, &event); err != nil {
		slog.Error("Unmarshal failed", "err", err)
		return err
	}

	return h(event)
}
