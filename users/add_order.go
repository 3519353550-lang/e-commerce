package main

import (
	"zgw/ks/e-commerce/users/RabbitMQ"
	_ "zgw/ks/e-commerce/users/inits"
)

func main() {
	rabbitmq := RabbitMQ.NewRabbitMQSimple(RabbitMQ.AddOrder)
	rabbitmq.AddOrderConsumeSimple()
}
