/*
 * High-Performance Mobile Counter System - Consumer Main
 * Author: Mutiara Febrianti Rukmana
 * NIM: 2311081026
 * Date: March 30, 2026
 * Description: Worker daemon listening to queues (per workflows).
 */

package main

import (
	"log/slog"
	"os"

	"notification_consumer/consumer"
	"notification_consumer/consumer/handlers"
	"notification_consumer/pkg/rabbitmq"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	mgr := rabbitmq.NewConnManager("")
	if err := mgr.Setup(); err != nil {
		slog.Error("Setup failed", "err", err)
		os.Exit(1)
	}
	defer mgr.Close()

	ch := mgr.Channel()
	ch.Qos(10, 1, true)

	disp := consumer.NewDispatcher()
	disp.Register("counter.topup", handlers.TopUpHandler)

	msgs, err := ch.Consume("topup_queue", "", false, false, false, false, nil)
	if err != nil {
		slog.Error("Consume failed", "err", err)
		os.Exit(1)
	}

	slog.Info("Consumer started...")
	for msg := range msgs {
		if err := disp.Route(msg.RoutingKey, msg.Body); err != nil {
			slog.Error("Dispatch failed", "err", err)
			msg.Nack(false, false)

			continue
		}
		msg.Ack(false)
	}
}
