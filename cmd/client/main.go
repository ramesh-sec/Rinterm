// Author: Ramesh Reddy <rameshreddybalireddy@gmail.com>

package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/ramesh-sec/Rinterm/internal/client"
	"github.com/sirupsen/logrus"
)

func main() {
	// Command line flags
	serverURL := flag.String("server", "ws://localhost:8443", "Server WebSocket URL")
	token := flag.String("token", "default-secret-token", "Registration token")
	shell := flag.String("shell", "/bin/bash", "Default shell")
	flag.Parse()

	logger := logrus.New()
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	// Create client config
	config := client.DefaultClientConfig()
	config.ServerURL = *serverURL
	config.Token = *token
	config.Terminal.Shell = *shell

	// Create client
	c := client.NewClient(config)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		logger.Info("Received shutdown signal")
		c.Disconnect()
		os.Exit(0)
	}()

	// Print banner
	fmt.Printf("\n")
	fmt.Printf("═══════════════════════════════════════════════════════════\n")
	fmt.Printf("  Rinterm Client\n")
	fmt.Printf("═══════════════════════════════════════════════════════════\n")
	fmt.Printf("  Server:       %s\n", config.ServerURL)
	fmt.Printf("  Shell:        %s\n", config.Terminal.Shell)
	fmt.Printf("═══════════════════════════════════════════════════════════\n")
	fmt.Printf("\n")

	// Run client with auto-reconnect
	c.Run()
}

