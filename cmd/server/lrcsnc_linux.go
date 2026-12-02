//go:build linux

package server

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"lrcsnc/internal/cache"
	"lrcsnc/internal/config"
	"lrcsnc/internal/pkg/global"
	"lrcsnc/internal/pkg/log"
	"lrcsnc/internal/player"
	"lrcsnc/internal/player/controllers/mpris"
	"lrcsnc/internal/server"
	setup "lrcsnc/internal/setup/server"
	"lrcsnc/internal/sync"
)

func Start() int {
	// Handle all the general setup...
	setup.Setup()
	// ...and check for dependencies
	setup.CheckDependencies()

	// A Linux build sets the player controller to MPRIS
	player.Controller = mpris.Controller

	// Start the USR1 signal listener for config updates
	// TODO: replace with live file watcher (or Viper)
	usr1Sig := make(chan os.Signal, 1)
	signal.Notify(usr1Sig, syscall.SIGUSR1)

	go func() {
		for {
			<-usr1Sig
			config.Update()
		}
	}()

	// Initialize the server
	server.InitServer()
	defer server.CloseServer()

	cache.Init()
	defer cache.Close()

	// Deploy the main watchers
	sync.Start()

	// Initialize the player listener session
	err := player.Controller.Connect()
	if err != nil {
		log.Fatal("cmd", "Error when configuring player controller. Check logs for more info.")
	}
	defer player.Controller.Disconnect()

	// Start the USR2 signal listener for cache removal
	usr2Sig := make(chan os.Signal, 1)
	signal.Notify(usr2Sig, syscall.SIGUSR2)

	go func() {
		for range usr2Sig {
			song := global.Player.P.Song
			cache.StorageInstance.Remove(&song)
		}
	}()

	exitSigs := make(chan os.Signal, 1)
	signal.Notify(exitSigs, syscall.SIGINT, syscall.SIGTERM)

	log.Info("cmd", "lrcsnc has started.")
	fmt.Println("lrcsnc has started the server. Use any client to connect, e.g. \"lrcsnc-client\"")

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
