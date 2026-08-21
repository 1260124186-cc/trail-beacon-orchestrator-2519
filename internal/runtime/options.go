package runtime

import (
	"net/http"
	"time"
)

type ServerOptions struct {
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
}

func DefaultOptions() ServerOptions {
	return ServerOptions{ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second}
}
func (o ServerOptions) Apply(server *http.Server) *http.Server {
	server.ReadHeaderTimeout = o.ReadHeaderTimeout
	server.ReadTimeout = o.ReadTimeout
	server.WriteTimeout = o.WriteTimeout
	server.IdleTimeout = o.IdleTimeout
	return server
}
func (o ServerOptions) Valid() bool {
	return o.ReadHeaderTimeout > 0 && o.ReadTimeout >= o.ReadHeaderTimeout && o.WriteTimeout > 0 && o.IdleTimeout >= o.WriteTimeout
}
func AddressFromEnv(defaultValue string) string {
	if defaultValue == "" {
		return ":18080"
	}
	return defaultValue
}
func GracePeriod() time.Duration { return 5 * time.Second }
