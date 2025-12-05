package broker

import (
    "context"
    "time"

    amqp "github.com/rabbitmq/amqp091-go"
)

type Broker struct {
    conn    *amqp.Connection
    channel *amqp.Channel
}

func NewBroker(url string) (*Broker, error) {
    conn, err := amqp.Dial(url)
    if err != nil {
        return nil, err
    }

    ch, err := conn.Channel()
    if err != nil {
        conn.Close()
        return nil, err
    }

    return &Broker{conn: conn, channel: ch}, nil
}

func (b *Broker) DeclareExchange(name, kind string, durable, autoDelete, internal, noWait bool, args amqp.Table) error {
    return b.channel.ExchangeDeclare(name, kind, durable, autoDelete, internal, noWait, args)
}

func (b *Broker) DeclareQueue(name string, durable, autoDelete, exclusive, noWait bool, args amqp.Table) (amqp.Queue, error) {
    return b.channel.QueueDeclare(name, durable, autoDelete, exclusive, noWait, args)
}

func (b *Broker) BindQueue(queueName, exchangeName, routingKey string, noWait bool, args amqp.Table) error {
    return b.channel.QueueBind(queueName, routingKey, exchangeName, noWait, args)
}

func (b *Broker) Publish(exchange, routingKey string, body []byte, persistent bool) error {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    delivery := amqp.Transient
    if persistent {
        delivery = amqp.Persistent
    }

    return b.channel.PublishWithContext(ctx,
        exchange,
        routingKey,
        false,   // mandatory
        false,   // immediate
        amqp.Publishing{
            ContentType:  "application/json",
            Body:         body,
            DeliveryMode: uint8(delivery),
            Timestamp:    time.Now(),
        })
}

func (b *Broker) Consume(queueName, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp.Table) (<-chan amqp.Delivery, error) {
    return b.channel.Consume(queueName, consumer, autoAck, exclusive, noLocal, noWait, args)
}

func (b *Broker) Close() {
    b.channel.Close()
    b.conn.Close()
}
