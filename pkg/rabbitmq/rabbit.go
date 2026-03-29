package rabbitmq

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	Exchange = "counter_exchange"
	AMQPURL  = "amqp://guest:guest@localhost:5672/"
)

type ConnManager struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	url     string
}

func NewConnManager(url string) *ConnManager {
	if url == "" {
		url = AMQPURL
	}
	mgr := &ConnManager{url: url}
	mgr.connect()
	return mgr
}

func (m *ConnManager) connect() {
	var err error
	backoff := time.Millisecond * 100
	for {
		m.conn, err = amqp.Dial(m.url)
		if err != nil {
			slog.Error("RabbitMQ connect failed", "err", err)
			time.Sleep(backoff)
			backoff = min(backoff*2, time.Second*30)
			continue
		}

		closeChan := make(chan *amqp.Error)
		m.conn.NotifyClose(closeChan)

		go func() {
			reason := <-closeChan
			m.handleReconnect(reason)
		}()

		m.channel, err = m.conn.Channel()
		if err == nil {
			slog.Info("RabbitMQ connected")
			return
		}

		m.conn.Close()
		slog.Error("Channel failed", "err", err)
		time.Sleep(backoff)
		backoff = min(backoff*2, time.Second*30)
	}
}

func (m *ConnManager) handleReconnect(err *amqp.Error) {
	slog.Error("RabbitMQ closed", "reason", err)
	<-time.After(time.Second)
	m.connect()
}

func min(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

func (m *ConnManager) Setup() error {
	err := m.channel.ExchangeDeclare(
		Exchange, "direct", true, false, false, false, nil,
	)
	if err != nil {
		return err
	}
	queueBindings := []struct {
		name string
		key  string
	}{
		{"topup_queue", "counter.topup"},
		{"notify_queue", "counter.notify"},
		{"report_queue", "counter.report"},
	}
	for _, qb := range queueBindings {
		_, err := m.channel.QueueDeclare(
			qb.name, true, false, false,
			false, nil,
		)
		if err != nil {
			return err
		}
		err = m.channel.QueueBind(
			qb.name, qb.key, Exchange, false, nil,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (m *ConnManager) PublishEvent(key string, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("json marshal: %w", err)
	}
	return m.channel.Publish(
		Exchange, key, false, false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

func (m *ConnManager) Channel() *amqp.Channel {
	return m.channel
}

func (m *ConnManager) Close() error {
	if m.channel != nil {
		m.channel.Close()
	}
	if m.conn != nil {
		return m.conn.Close()
	}
	return nil
}
