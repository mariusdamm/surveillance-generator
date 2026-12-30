package main

import (
	"log"

	"github.com/caarlos0/env"
	"github.com/mariusdamm/udp-generator/internal/config"
)

func main() {
	var cfg config.Config
	err := env.Parse(&cfg)
	if err != nil {
		log.Fatalf("error while reading config: %v", err)
	}
}
