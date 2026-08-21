package config

import "os"

type Config struct {
	Address      string
	StaleMinutes int
}

func Load() Config {
	address := os.Getenv("TRAIL_BEACON_ADDR")
	if address == "" {
		address = ":18080"
	}
	return Config{Address: address, StaleMinutes: 15}
}
func (c Config) IsValid() bool  { return c.Address != "" && c.StaleMinutes > 0 }
func (c Config) String() string { return c.Address }
