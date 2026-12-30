package config

type Config struct {
	UDP_SERVER_HOSTNAME string `env:"UDP_SERVER_HOSTNAME,required"`
	UDP_SERVER_PORT     string `env:"UDP_SERVER_PORT,required"`
}
