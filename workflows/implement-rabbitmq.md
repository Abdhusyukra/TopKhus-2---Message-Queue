# RabbitMQ Integration Workflow

**High-Performance Mobile Counter System**  
**Author**: Mutiara Febrianti Rukmana (NIM: 2311081026)  
**Date**: March 30, 2026

Step-by-step guide to implement RabbitMQ Publisher-Subscriber pattern.

## 1. Exchange & Queue Setup
- **Exchange**: `counter_exchange` (type: `direct`).
- **Queues & Bindings**:
  | Queue          | Durable | Routing Key       | Description             |
  |----------------|---------|-------------------|-------------------------|
  | `topup_queue`  | Yes     | `counter.topup`   | Transaction processing |
  | `notify_queue` | Yes     | `counter.notify`  | Notifications          |
  | `report_queue` | Yes     | `counter.report`  | Audit reports          |

**Code Snippet** (in `pkg/rabbitmq/setup.go`):
```go
func SetupRabbitMQ(conn *amqp.Connection) error {
    ch, err := conn.Channel()
    if err != nil { return err }

    // Declare exchange
    err = ch.ExchangeDeclare(
        "counter_exchange", "direct", true, false, false, false, nil)
    if err != nil { return err }

    // Declare queues and bind
    queues := []struct {
        name    string
        key     string
    }{
        {"topup_queue", "counter.topup"},
        {"notify_queue", "counter.notify"},
        {"report_queue", "counter.report"},
    }
    for _, q := range queues {
        _, err = ch.QueueDeclare(q.name, true, false, false, false, nil)
        if err != nil { return err }
        err = ch.QueueBind(q.name, q.key, "counter_exchange", false, nil)
        if err != nil { return err }
    }
    return nil
}
```

## 2. Publisher Logic
- **Centralized Function**: `PublishEvent(routingKey string, payload interface{})`.
- Use JSON marshaling, confirm publishing.

**Code Snippet** (in `pkg/rabbitmq/publisher.go`):
```go
func PublishEvent(ch *amqp.Channel, exchange, routingKey string, payload interface{}) error {
    body, err := json.Marshal(payload)
    if err != nil { return err }

    err = ch.Publish(
        exchange,    // counter_exchange
        routingKey,  // e.g., "counter.topup"
        false,       // mandatory
        false,       // immediate
        amqp.Publishing{
            ContentType: "application/json",
            Body:        body,
        })
    return err  // Publisher confirms in prod
}

// Usage in Service
func (s *TopUpService) ProcessTopUp(req TopUpRequest) error {
    payload := TopUpEvent{TransactionID: req.ID, Amount: req.Amount}
    return PublishEvent(ch, "counter_exchange", "counter.topup", payload)
}
```

## 3. Consumer Logic
- **Worker Daemon**: Infinite loop consuming from all queues.
- **Routing**: Switch on routing key to dispatch to handlers.

**Code Snippet** (in `cmd/worker/main.go`):
```go
func main() {
    conn := NewRabbitMQConnWithReconnect()  // From agent-rules
    defer conn.Close()
    SetupRabbitMQ(conn)

    ch, _ := conn.Channel()
    ch.Qos(10, 1, true)  // Prefetch

    // Listen to multiple queues via dispatcher
    msgs, _ := ch.Consume("topup_queue", "", true, false, false, false, nil)
    // ... similar for other queues; merge into dispatcher

    dispatcher := NewDispatcher()
    dispatcher.Register("counter.topup", topupHandler)
    dispatcher.Register("counter.notify", notifyHandler)
    dispatcher.Register("counter.report", reportHandler)

    forever := make(chan bool)
    go func() {
        for d := range msgs {
            dispatcher.Route(d.RoutingKey, d.Body)  // Switch-case or map
        }
    }()
    <-forever
}

// Dispatcher (router pattern)
type Dispatcher struct {
    handlers map[string]HandlerFunc
}
func (d *Dispatcher) Route(key string, body []byte) {
    if h, ok := d.handlers[key]; ok {
        var payload EventPayload  // JSON unmarshal
        json.Unmarshal(body, &payload)
        h(payload)  // Call handler
    }
}
```

## Testing & Validation
1. `docker run -d --name rabbitmq rabbitmq:3-management`
2. Run Publisher: `curl -X POST /topup -d '{"amount":10000}'`
3. Monitor queues in RabbitMQ UI.

**Next**: Implement handlers per `agent/agent-rules.md`.

