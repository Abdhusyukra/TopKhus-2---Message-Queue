# Agent Rules: Senior Golang Developer Guidelines

**Role**: Senior Golang Developer for High-Performance Mobile Counter System (Go + RabbitMQ).  
**Author**: Mutiara Febrianti Rukmana (NIM: 2311081026)  
**Date**: March 30, 2026

These **mandatory rules** ensure production-grade code: scalable, reliable, well-documented, following Clean Architecture and best practices.

## 1. Publisher (API) Structure
- **Pattern**: Controller → Service (strict separation).
  - **Controllers**: Handle HTTP requests (e.g., Gin/Echo), input validation, call Services.
  - **Services**: Business logic, orchestrate publishing to RabbitMQ.
- Example:
  ```go
  // Controller
  func (h *TopUpHandler) HandleTopUp(c *gin.Context) {
      // Validate request, call service.PublishTopUp()
  }
  ```

## 2. Consumer (Worker) Modularity
- **Separate Handlers**: One per domain.
  | Handler          | Routing Key     | Responsibility                  |
  |------------------|-----------------|---------------------------------|
  | TopUpHandler     | `counter.topup` | Validate/finalize transactions |
  | NotifyHandler    | `counter.notify`| Send SMS/WA simulations        |
  | ReportHandler    | `counter.report`| Audit logs/reports             |
- Register dynamically: `consumer.AddHandler("counter.topup", topupHandler)`.

## 3. RabbitMQ Connection Management
- **Auto-Reconnect Logic**: Use `streadway/amqp` with exponential backoff.
  ```go
  // Connection factory with reconnect
  func NewRabbitMQConn() (*amqp.Connection, error) {
      // Implement retry loop, notify on close
  }
  ```
- Declare exchange/queues on startup with error handling.

## 4. Message Payloads
- **Format**: JSON only (struct tags: `json:"field"`).
- **Validation**: Use `validator.v10` on unmarshal.
- Example Payload:
  ```json
  {"transaction_id": "uuid", "phone": "08123456789", "amount": 10000}
  ```

## 5. Documentation Standards
- **Professional Comments**: Every technical decision (e.g., `// Why: Use prefetch=10 for balance throughput/latency`).
- **Code Headers**: All files (.go):
  ```go
  /*
   * High-Performance Mobile Counter System
   * Author: Mutiara Febrianti Rukmana
   * NIM: 2311081026
   * Date: March 30, 2026
   * Description: [brief]
   */
  ```

## Enforcement
- Linters: golangci-lint (100% coverage).
- Tests: Table-driven for handlers/services.
- Commit Message: `feat(publisher): add controller-service layer [rule-1]`.

Follow these for all implementations to achieve 99.9% uptime and 1000+ TPS.

