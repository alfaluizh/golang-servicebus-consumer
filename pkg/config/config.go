package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServiceBusConnectionString string
	ServiceBusQueue            string
}

func Load() Config {
	godotenv.Load()

	return Config{
		ServiceBusConnectionString: os.Getenv("SERVICEBUS_CONNECTION_STRING"),
		ServiceBusQueue:            os.Getenv("SERVICEBUS_QUEUE"),
	}

}
