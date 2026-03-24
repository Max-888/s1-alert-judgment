package storage

import (
	"context"

	"github.com/apache/pulsar-client-go/pulsar"
)

type PulsarClient struct {
	client   pulsar.Client
	consumer pulsar.Consumer
}

func NewPulsarClient(url string) (*PulsarClient, error) {
	client, err := pulsar.NewClient(pulsar.ClientOptions{
		URL: url,
	})
	if err != nil {
		return nil, err
	}

	return &PulsarClient{client: client}, nil
}

func (pc *PulsarClient) CreateConsumer(topic string) (pulsar.Consumer, error) {
	consumer, err := pc.client.Subscribe(pulsar.ConsumerOptions{
		Topic:            topic,
		SubscriptionName: "s1-alert-judgment",
	})
	if err != nil {
		return nil, err
	}

	pc.consumer = consumer
	return consumer, nil
}

func (pc *PulsarClient) Receive(ctx context.Context) (pulsar.Message, error) {
	return pc.consumer.Receive(ctx)
}

func (pc *PulsarClient) Ack(msg pulsar.Message) {
	pc.consumer.Ack(msg)
}

func (pc *PulsarClient) Close() error {
	if pc.consumer != nil {
		pc.consumer.Close()
	}
	if pc.client != nil {
		pc.client.Close()
	}
	return nil
}
