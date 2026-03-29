# High-Performance Mobile Counter System (Go + RabbitMQ)

## Background
This system manages high-frequency mobile top-up transactions. It uses a message-driven architecture to ensure the API remains responsive while tasks are processed in the background.

## Author Identity
- **Name**: Mutiara Febrianti Rukmana
- **NIM**: 2311081026
- **Date**: March 30, 2026

## Scope & Key Features
The system is split into two modules:

### Publisher (API)
Accepts top-up requests and publishes them to RabbitMQ.

### Consumer (Worker)
Processes tasks from the queue:
- **a) Transaction Processing**: Validating and finalizing top-ups.
- **b) Notification Service**: Simulating SMS/WA alerts for successful transactions.
- **c) Audit Logging**: Generating transaction reports asynchronously.
