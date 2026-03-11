package main

import (
	"github.com/alfaluizh/golang-servicebus-consumer/internal/consumer"
	"github.com/alfaluizh/golang-servicebus-consumer/pkg/config"
)

func main() {
	cfg := config.Load()

	c := consumer.NewConsumer(cfg.ServiceBusConnectionString, cfg.ServiceBusQueue)
	c.Start()

}
