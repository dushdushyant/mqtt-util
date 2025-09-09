package utils

import (
	"log"
	"github.com/eclipse/paho.mqtt.golang"
)

func Publish(client mqtt.Client, topic string, qos byte, payload string) {
	token := client.Publish(topic, qos, false, payload)
	token.Wait()
		log.Printf("Published message to topic %s: %s", topic, payload)
}
