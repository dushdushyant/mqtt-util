
package utils

import (
	"fmt"
	"log"
	"github.com/eclipse/paho.mqtt.golang"
)

func Subscribe(client mqtt.Client, topic string, qos byte) {
	fmt.Printf("Subscribed to topic: %s\n", topic)
	client.Subscribe(topic, qos, func(client mqtt.Client, msg mqtt.Message) {
			fmt.Printf("Received message: %s\n", string(msg.Payload()))
			log.Println("Message received on topic:", msg.Topic(), "Message:", string(msg.Payload()))
	})
}
