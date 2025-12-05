package main

import (
	"log/slog"
	"notifications-service/config"
	"notifications-service/internal/broker"
	"notifications-service/pkg/logger"
	"os"
	"os/signal"
	"syscall"
)

func processNotification(email string) error {
	slog.Info("notifications_service: processing notification", "email", email)
	return nil
}

func main() {
	cfg := config.MustLoad("../../config/config.yaml")

	logger := logger.SetupLogger(cfg)
	slog.SetDefault(logger)

	slog.Info("notifications_service: starting...")

	rmq, err := broker.NewBroker(cfg.RabbitMQ.Url)
	if err != nil {
		slog.Error("notifications_service: failed to connect to rabbitmq", "error", err)
		return
	}
	slog.Info("notifications_service: connected to rabbitmq", "url", cfg.RabbitMQ.Url)

	if err := rmq.DeclareExchange("notifications", "direct", true, false, false, false, nil); err != nil {
		slog.Error("notifications_service: failed to declare exchange", "error", err, "exchange", "notifications")
		return
	}
	slog.Info("notifications_service: exchange declared successfully", "exchange", "notifications", "kind", "direct")

	if _, err := rmq.DeclareQueue("notifications.user.registered", true, false, false, false, nil); err != nil {
		slog.Error("notifications_service: failed to declare queue", "error", err, "queue", "notifications.user.registered")
		return
	}
	slog.Info("notifications_service: queue declared successfully", "queue", "notifications.user.registered")

	if err := rmq.BindQueue("notifications.user.registered", "notifications", "user.registered", false, nil); err != nil {
		slog.Error("notifications_service: failed to bind queue", "error", err, "queue", "notifications.user.registered", "exchange", "notifications")
		return
	}
	slog.Info("notifications_service: queue bound successfully", "queue", "notifications.user.registered", "exchange", "notifications", "routing_key", "user.registered")

	defer rmq.Close()
	slog.Info("notifications_service: RabbitMQ resources will be cleaned up on shutdown")

	slog.Debug("notifications_service: registering consumer for queue", "queue", "notifications.user.registered")
	msgs, err := rmq.Consume("notifications.user.registered", "", false, false, false, false, nil)
	if err != nil {
		slog.Error("notifications_service: failed to register consumer", "error", err, "queue", "notifications.user.registered")
		return
	}
	slog.Info("notifications_service: consumer registered successfully", "queue", "notifications.user.registered")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	slog.Info("notifications_service: consumer started and waiting for messages")

	go func() {
		for msg := range msgs {
			slog.Info("notifications_service: message received", "body", string(msg.Body), "delivery_tag", msg.DeliveryTag)

			if err := processNotification(string(msg.Body)); err != nil {
				slog.Error("notifications_service: failed to process message", "error", err, "body", string(msg.Body))
				msg.Nack(false, true) 
				continue
			}

			msg.Ack(false)
			slog.Debug("notifications_service: message acknowledged", "delivery_tag", msg.DeliveryTag)
		}

		slog.Info("notifications_service: consumer channel closed")

	}()

	<-sig
	slog.Info("notifications_service: received shutdown signal, gracefully shutting down...")
}
