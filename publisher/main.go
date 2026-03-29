/*
 * High-Performance Mobile Counter System - Publisher Main (API Server)
 * Author: Mutiara Febrianti Rukmana
 * NIM: 2311081026
 * Date: March 30, 2026
 * Description: Gin API server for top-up requests (immediate Pending response).
 */

package main

import (
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	"notification_consumer/pkg/rabbitmq"
	"notification_consumer/publisher/controller"
	"notification_consumer/publisher/service"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))

	// RabbitMQ
	mgr := rabbitmq.NewConnManager("")
	if err := mgr.Setup(); err != nil {
		slog.Error("Setup failed", "err", err)
		os.Exit(1)
	}
	defer mgr.Close()

	// Services & Controllers
	topupSvc := service.NewTopUpService(mgr)
	topupCtrl := controller.NewTopUpController(topupSvc)

	// Gin router
	r := gin.Default()
	r.POST("/topup", topupCtrl.HandleTopUp)

	slog.Info("Publisher API starting on :8080")
	r.Run(":8080")
}
