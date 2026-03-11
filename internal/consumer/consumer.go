package consumer

import (
	"context"
	"log"

	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azservicebus"
)

type Consumer struct {
	client *azservicebus.Client
	queue  string
}

func NewConsumer(conn, queue string) *Consumer {

	client, err := azservicebus.NewClientFromConnectionString(conn, nil)
	if err != nil {
		panic(err)
	}

	return &Consumer{
		client: client,
		queue:  queue,
	}

}

func (c *Consumer) Start() {

	ctx := context.Background()

	receiver, err := c.client.NewReceiverForQueue(c.queue, nil)
	if err != nil {
		panic(err)
	}
	defer receiver.Close(ctx)

	log.Println("Listening for message...")

	for {

		messages, err := receiver.ReceiveMessages(ctx, 1, nil)
		if err != nil {
			log.Printf("Error receiving message: %v", err)
			continue
		}

		for _, message := range messages {
			log.Printf("Received message: %s", string(message.Body))
			replyMessage(c, message, ctx)

			err = receiver.CompleteMessage(ctx, message, nil)
			if err != nil {
				log.Printf("Error completing message: %v", err)
			}
		}
	}
}

func replyMessage(c *Consumer, message *azservicebus.ReceivedMessage, ctx context.Context) {
	if message.ReplyTo != nil {
		sender, err := c.client.NewSender(*message.ReplyTo, nil)
		if err != nil {
			log.Printf("Error creating sender: %v", err)
			return
		}

		replyMessage := azservicebus.Message{
			Body: []byte("Reply to: " + string(message.Body)),
		}

		if message.CorrelationID != nil {
			replyMessage.CorrelationID = message.CorrelationID
		}

		err = sender.SendMessage(ctx, &replyMessage, nil)
		if err != nil {
			log.Printf("Error sending reply message: %v", err)
		}
	}
}
