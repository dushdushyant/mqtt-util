
# mqtt-util

Go-based MQTT utility supporting both subscriber and publisher modes.

## Features
- Reads configuration from `config.yaml`
- Connects to an MQTT broker (supports plain and TLS/MQTTS)
- Subscriber mode: subscribes to a topic and prints received messages
- Publisher mode: publishes a message to a topic (message can be passed as a command-line argument)

## Usage
1. Edit `config.yaml` with your MQTT broker details and set `mode` to `subscriber` or `publisher`.
2. Build the application:
    ```sh
    go build -o mqtt-util.exe main.go   # Windows
    go build -o mqtt-util-linux main.go # Linux
    ```
3. Run the application:
    - **Subscriber mode:**
       ```sh
       ./mqtt-util.exe
       # or
       ./mqtt-util-linux
       ```
    - **Publisher mode:**
       ```sh
       ./mqtt-util.exe "Your message here"
       # or
       ./mqtt-util-linux "Your message here"
       ```

## Configuration Example (`config.yaml`)
```yaml
hostname: "test.mosquitto.org"
port: 1883
username: ""
password: ""
qos: 0
client_id: "mqtt-util-client"
topic: "test/topic"
mode: "subscriber" # or "publisher"
# For MQTTS (TLS):
# ca_cert: "path/to/ca.crt"
# client_cert: "path/to/client.crt"
# client_key: "path/to/client.key"
```

## Project Structure
- `main.go` - Main application logic
- `utils/subscriber.go` - Subscriber logic
- `utils/publisher.go` - Publisher logic
- `config.yaml` - Configuration file

## License
MIT
