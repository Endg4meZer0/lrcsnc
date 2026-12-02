//go:build linux

package client

import (
	"fmt"
	"lrcsnc/internal/client"
	"lrcsnc/internal/pkg/log"
	setup "lrcsnc/internal/setup/client"
	"os"
	"os/signal"
	"syscall"
)

func Start() int {
	// Handle all the general setup
	setup.Setup()

	// Initialize the client
	client.InitClient()
	defer client.Close()

	exitSigs := make(chan os.Signal, 1)
	signal.Notify(exitSigs, syscall.SIGINT, syscall.SIGTERM)

	log.Info("cmd", "lrcsnc-client has started.")

	select {
	case <-exitSigs:
		log.Info("cmd", "Exit signal received, bye!")
		fmt.Println("Exit signal received, bye!")
		return 0
	case <-log.FatalErrorCh:
		return 1
	}
}

func main() {
	os.Exit(Start())
}
