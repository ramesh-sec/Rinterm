// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/ramesh-sec/Rinterm/internal/server"
	"github.com/sirupsen/logrus"
)

func main() {
	// Command line flags
	host := flag.String("host", "0.0.0.0", "Server host")
	port := flag.Int("port", 8443, "Server port")
	token := flag.String("token", "default-secret-token", "Registration token")
	tlsEnabled := flag.Bool("tls", false, "Enable TLS")
	tlsCert := flag.String("tls-cert", "", "TLS certificate file")
	tlsKey := flag.String("tls-key", "", "TLS key file")
	flag.Parse()

	logger := logrus.New()
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	// Create server config
	config := server.DefaultServerConfig()
	config.Host = *host
	config.Port = *port
	config.Token = *token
	config.TLS.Enabled = *tlsEnabled
	config.TLS.CertFile = *tlsCert
	config.TLS.KeyFile = *tlsKey

	// Validate TLS config
	if config.TLS.Enabled && (config.TLS.CertFile == "" || config.TLS.KeyFile == "") {
		logger.Fatal("TLS enabled but cert or key file not specified")
	}

	// Create and start server
	srv := server.NewServer(config)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("Received shutdown signal")
		srv.Shutdown()
		os.Exit(0)
	}()

	// Start server
	protocol := "http"
	if config.TLS.Enabled {
		protocol = "https"
	}

	logger.WithFields(logrus.Fields{
		"host":     config.Host,
		"port":     config.Port,
		"protocol": protocol,
	}).Info("Starting Rinterm Server")

	fmt.Printf("\n")
	fmt.Printf("═══════════════════════════════════════════════════════════\n")
	fmt.Printf("  Rinterm - Interactive Terminal Server\n")
	fmt.Printf("═══════════════════════════════════════════════════════════\n")
	fmt.Printf("  Web UI:       %s://%s:%d\n", protocol, config.Host, config.Port)
	fmt.Printf("  API:          %s://%s:%d/api/clients\n", protocol, config.Host, config.Port)
	fmt.Printf("  Health:       %s://%s:%d/health\n", protocol, config.Host, config.Port)
	fmt.Printf("═══════════════════════════════════════════════════════════\n")
	fmt.Printf("\n")

	if err := srv.Start(); err != nil {
		logger.WithError(err).Fatal("Server failed to start")
	}
}

