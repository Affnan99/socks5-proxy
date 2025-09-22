package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/yourusername/socks5-proxy/internal/config"
	"github.com/yourusername/socks5-proxy/internal/proxy"
	"github.com/yourusername/socks5-proxy/web"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig("config/config.json")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create a new proxy instance and set up the proxy with authentication
	proxyServer := proxy.NewProxy(cfg)

	// Start the SOCKS5 proxy server in a separate goroutine
	go func() {
		log.Printf("Starting SOCKS5 proxy on port %d", cfg.ProxyPort)
		if err := proxyServer.Start(); err != nil {
			log.Fatalf("Failed to start proxy: %v", err)
		}
	}()

	// Start the web UI server
	webServer := web.NewServer(cfg)
	log.Printf("Starting web UI on port %d", cfg.WebPort)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", cfg.WebPort), webServer.Router()))
}
