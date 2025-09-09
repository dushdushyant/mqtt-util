# mqtt-util

A simple Go application to subscribe to an MQTT topic using configurable parameters.

## Features
- Reads configuration from `config.yaml`
- Connects to an MQTT broker
- Subscribes to a topic and prints received messages

## Usage
1. Edit `config.yaml` with your MQTT broker details.
2. Build and run the application:
   ```sh
   go run main.go
   ```

## Configuration
See `config.yaml` for all available options.
