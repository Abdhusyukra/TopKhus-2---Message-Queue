/*
 * High-Performance Mobile Counter System - TopUp Controller
 * Author: Mutiara Febrianti Rukmana
 * NIM: 2311081026
 * Date: March 30, 2026
 * Description: HTTP handlers (Gin).
 */

package controller

import (
	"net/http"

	"notification_consumer/domain"
	"notification_consumer/publisher/service"

	"github.com/gin-gonic/gin"
)

type TopUpController struct {
	service *service.TopUpService
}

func NewTopUpController(svc *service.TopUpService) *TopUpController {
	return &TopUpController{service: svc}
}

func (c *TopUpController) HandleTopUp(g *gin.Context) {
	var req domain.TopUpRequest
	if err := g.ShouldBindJSON(&req); err != nil {
		g.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event, err := c.service.ProcessTopUp(req)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process"})
		return
	}

	// Immediate response - async processing
	g.JSON(http.StatusAccepted, gin.H{
		"status":         "Pending",
		"transaction_id": event.TransactionID,
		"message":        "Transaction queued for processing",
	})
}
