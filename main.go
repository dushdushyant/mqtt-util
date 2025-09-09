package main

import (
	"fmt"
	"log"
	"os"

	"gopkg.in/yaml.v2"
	"github.com/eclipse/paho.mqtt.golang"
	"gopkg.in/natefinch/lumberjack.v2"
	"mqtt-util/utils"
)

type Config struct {
	Hostname  string `yaml:"hostname"`
	Port      int    `yaml:"port"`
	Username  string `yaml:"username"`
	Password  string `yaml:"password"`
	Qos       byte   `yaml:"qos"`
	ClientID  string `yaml:"client_id"`
	Topic     string `yaml:"topic"`
	Mode      string `yaml:"mode"`
	LogFile   string `yaml:"log_file"`
}

func loadConfig(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cfg Config
	decoder := yaml.NewDecoder(f)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func main() {
	// Load config first to get log file name
	cfg, err := loadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	logFile := cfg.LogFile
	if logFile == "" {
		logFile = "mqtt-util.log"
	}
	log.SetOutput(&lumberjack.Logger{
		Filename:   logFile,
		MaxSize:    5, // megabytes
		MaxBackups: 3,
		MaxAge:     28, //days
		Compress:   true,
	})

	// Reload config in case log file setup changes anything (optional, but keep single instance)
	// cfg, err = loadConfig("config.yaml")
	// if err != nil {
	//     log.Fatalf("Failed to load config: %v", err)
	// }

	opts := mqtt.NewClientOptions()
	broker := fmt.Sprintf("tcp://%s:%d", cfg.Hostname, cfg.Port)
	opts.AddBroker(broker)
	opts.SetClientID(cfg.ClientID)
	if cfg.Username != "" {
		opts.SetUsername(cfg.Username)
	}
	if cfg.Password != "" {
		opts.SetPassword(cfg.Password)
	}

	opts.SetAutoReconnect(true)
	opts.SetMaxReconnectInterval(30 * 1e9) // 30 seconds

	opts.OnConnect = func(c mqtt.Client) {
		log.Println("MQTT client connected.")
	}
	opts.OnConnectionLost = func(c mqtt.Client, err error) {
		log.Printf("MQTT connection lost: %v. Attempting to reconnect...", err)
	}

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("Failed to connect: %v", token.Error())
	}
	defer client.Disconnect(250)

	switch cfg.Mode {
	case "subscriber":
		utils.Subscribe(client, cfg.Topic, cfg.Qos)
		select {} // Block forever
	case "publisher":
		msg := "Hello from publisher mode!"
		if len(os.Args) > 1 {
			msg = os.Args[1]
		}
		utils.Publish(client, cfg.Topic, cfg.Qos, msg)
	default:
		log.Fatalf("Unknown mode: %s. Use 'subscriber' or 'publisher' in config.", cfg.Mode)
	}
}
