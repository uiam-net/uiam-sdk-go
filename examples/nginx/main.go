// Command nginx runs the SDK handler on loopback behind an existing Nginx.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/uiam-net/uiam-sdk-go/nginxauth"
)

func duration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			log.Fatal(err)
		}
		return d
	}
	return fallback
}
func main() {
	handler, err := nginxauth.New(context.Background(), nginxauth.Config{
		Origin: os.Getenv("SITE_ORIGIN"), Issuer: os.Getenv("UIAM_ISSUER"),
		ClientID: os.Getenv("UIAM_CLIENT_ID"), ClientSecret: os.Getenv("UIAM_CLIENT_SECRET"), CacheTTL: duration("UIAM_CACHE_TTL", 30*time.Second),
		AbsoluteTTL: duration("UIAM_ABSOLUTE_TTL", 8*time.Hour), IdleTTL: duration("UIAM_IDLE_TTL", 30*time.Minute),
	})
	if err != nil {
		log.Fatal(err)
	}
	server := http.Server{Addr: "127.0.0.1:9181", Handler: handler, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(server.ListenAndServe())
}
