package config

type Config struct {
	UDP_SERVER_ADDRESS string `env:"UDP_SERVER_ADDRESS,required"`
}
