package utils

import (
	"fmt"
	"github.com/eclipse/paho.mqtt.golang"
)

func Subscribe(client mqtt.Client, topic string, qos byte) {
	fmt.Printf("Subscribed to topic: %s\n", topic)
	client.Subscribe(topic, qos, func(client mqtt.Client, msg mqtt.Message) {
		fmt.Printf("Received message: %s\n", msg.Payload())
	})
}
