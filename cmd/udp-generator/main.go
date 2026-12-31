package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/caarlos0/env"
	surveillancev1 "github.com/mariusdamm/apis/gen/go/surveillance/v1"
	"github.com/mariusdamm/udp-generator/internal/config"
	"github.com/segmentio/encoding/proto"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	var cfg config.Config
	if err := env.Parse(&cfg); err != nil {
		return fmt.Errorf("error while reading config: %w", err)
	}
	if cfg.UDP_SERVER_PORT < 1 || cfg.UDP_SERVER_PORT > 65535 {
		return fmt.Errorf("configured server port must be between 1 and 65535")
	}
	if cfg.SEND_INTERVALL_MS < 1 {
		return fmt.Errorf("configured send interval must be at least 1 ms")
	}

	if int64(cfg.SEND_INTERVALL_MS) > (1<<63-1)/int64(time.Millisecond) {
		return fmt.Errorf("configured send interval is too large")
	}
	interval := time.Duration(cfg.SEND_INTERVALL_MS) * time.Millisecond

	address := net.JoinHostPort(cfg.UDP_SERVER_HOSTNAME, strconv.Itoa(cfg.UDP_SERVER_PORT))
	addr, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		return fmt.Errorf("couldn’t resolve address: %w", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		return fmt.Errorf("connection failed: %w", err)
	}
	defer conn.Close()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-sig:
			return nil
		case <-ticker.C:
			observation := &surveillancev1.RadarObservation{
				Sac:             "ABC",
				Sic:             100,
				TimestampUnixMs: time.Now().UnixMilli(),
				RhoM:            12000,
				ThetaDeg:        45,
				AircraftId:      0xABC123,
				AltitudeFt:      25000,
			}

			payload, err := proto.Marshal(observation)
			if err != nil {
				return err
			}
			_, err = conn.Write(payload)
			message := []byte("Hello, UDP!")
			if _, err := conn.Write(message); err != nil {
				return fmt.Errorf("send failed: %w", err)
			}
		}
	}
}
