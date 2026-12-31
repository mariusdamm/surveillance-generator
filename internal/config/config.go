package config

type Config struct {
	UDP_SERVER_HOSTNAME string `env:"UDP_SERVER_HOSTNAME,required"`
	UDP_SERVER_PORT     int    `env:"UDP_SERVER_PORT,required"`
	SEND_INTERVALL_MS   int    `env:"SEND_INTERVALL_MS,required"`
}
