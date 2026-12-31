package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"time"

	"github.com/caarlos0/env"
	"github.com/mariusdamm/udp-generator/internal/config"
)

func main() {
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)

	var cfg config.Config
	err := env.Parse(&cfg)
	if err != nil {
		log.Fatalf("error while reading config: %v", err)
	}

	if cfg.UDP_SERVER_PORT < 1 {
		log.Fatalf("configured server port is smaller than 1")
	}
	if cfg.SEND_INTERVALL_MS < 1 {
		log.Fatalf("configured send internal is smaller than 1 ms")
	}

	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", cfg.UDP_SERVER_HOSTNAME, cfg.UDP_SERVER_PORT))
	if err != nil {
		log.Fatal("Couldn’t resolve address:", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		log.Fatal("Connection failed:", err)
	}
	defer conn.Close()

	ticker := time.NewTicker(time.Duration(cfg.SEND_INTERVALL_MS) * time.Millisecond)
	for {
		select {
		case <-sig:
			return
		case <-ticker.C:
			message := []byte("Hello, UDP!")
			_, err = conn.Write(message)
			if err != nil {
				log.Printf("Send failed: %v", err)
				return
			}
		}
	}
}
