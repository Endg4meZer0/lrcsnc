package client

import (
	"bufio"
	"encoding/json"
	"fmt"
	"lrcsnc/internal/pkg/event"
	"lrcsnc/internal/pkg/global"
	"lrcsnc/internal/pkg/log"
	"lrcsnc/internal/pkg/util/dynreplacer"
	"net"
	"os"
)

type client struct {
	conn   net.Conn
	reader *bufio.Reader

	outputDestination *os.File // The output destination handler, defaulted to os.Stdout
	outputPath        string   // The output path
	tempFile          string   // The path to a temp file for atomic writes

	hasActiveLine bool // A checkmark if there actually is some active text to be displayed
	activeLine    uint // The active line's index in the lyrics

	// A checkmark if there actually is some active word from the line to be displayed.
	// It's actually a bit more complicated than the counterpart in line's case, since this
	//   one will also always be false if the song has only line-synced lyrics.
	hasActiveWord bool
	activeWord    uint // The active word's index in the active line

	activeText  string
	pendingText string
	overwrite   string

	multiplier int

	templateReplacer   *dynreplacer.DynamicReplacer
	instrumentalActive bool
}

var cl client

func InitClient() {
	global.Config.M.Lock()

	log.Info("output/client", "Initializing client...")

	log.Info("output/client", "Trying to connect to server...")
	l, err := net.Dial(global.Config.C.Net.Protocol, global.Config.C.Net.ListenAt)
	if err != nil {
		log.Fatal("output/client", fmt.Sprintf("Failed to set up a client listening to %s using protocol %s: %s", global.Config.C.Net.ListenAt, global.Config.C.Net.Protocol, err.Error()))
	}
	log.Info("output/client", "Successfully connected to server at "+global.Config.C.Net.Protocol+"://"+global.Config.C.Net.ListenAt)

	cl = client{
		conn: l,
	}

	// Start the event reader
	cl.reader = bufio.NewReader(cl.conn)
	go func() {
		for {
			str, err := cl.reader.ReadString('\n')
			if err != nil {
				log.Fatal("output/client", "Reading data from server returned an error: "+err.Error())
			}
			log.Debug("output/client", "Received "+str+" from server.")

			var e event.Event
			err = json.Unmarshal([]byte(str), &e)
			if err != nil {
				log.Fatal("output/client", "Unexpected data received: "+str)
			}

			go ReceiveEvent(e)
		}
	}()

	// Initial check for config's output destination
	if global.Config.C.Client.Destination != "stdout" {
		cl.changeOutput()
	} else {
		cl.outputDestination = os.Stdout
		cl.outputPath = "/dev/stdout"
	}
	global.Config.M.Unlock()

	log.Info("output/client", "Output initialized, getting ready to roll.")

	cl.setTemplateReplacer()

	log.Info("output/client", "Client is ready.")
}

func ReceiveEvent(e event.Event) {
	log.Debug("output/client", fmt.Sprintf("Received new event: %v", e))
	cl.handleEvent(e)
}

func Close() {
	cl.close()
}

func (c *client) handleEvent(e event.Event) {
	switch e.Type {
	case event.EventTypeActiveWordChanged:
		c.handleActiveWordChanged(e.Data.(event.EventTypeActiveWordChangedData))
	case event.EventTypeActiveLineChanged:
		c.handleActiveLineChanged(e.Data.(event.EventTypeActiveLineChangedData))
	case event.EventTypeSongChanged:
		c.handleSongChanged(e.Data.(event.EventTypeSongChangedData))
	case event.EventTypePlayerChanged:
		c.handlePlayerChanged(e.Data.(event.EventTypePlayerChangedData))
	case event.EventTypePlaybackStatusChanged:
		c.handlePlaybackStatusChanged(e.Data.(event.EventTypePlaybackStatusChangedData))
	case event.EventTypeRateChanged:
		c.handleRateChanged(e.Data.(event.EventTypeRateChangedData))
	case event.EventTypeLyricsDataChanged:
		c.handleLyricsChanged(e.Data.(event.EventTypeLyricsDataChangedData))
	case event.EventTypeOverwriteRequired:
		c.handleOverwriteRequired(e.Data.(event.EventTypeOverwriteRequiredData))
	case event.EventTypeServerClosed:
		c.handleServerClosed(e.Data.(event.EventTypeServerClosedData))
	case event.EventTypeConfigReloaded:
		global.Config.M.Lock()
		if global.Config.C.Client.Destination != "stdout" && global.Config.C.Client.Destination != cl.outputPath {
			cl.changeOutput()
		} else if global.Config.C.Client.Destination == "stdout" {
			cl.outputDestination = os.Stdout
			cl.outputPath = "/dev/stdout"
		}
		global.Config.M.Unlock()
		log.Debug("output/client", "Updated config")
	}
}

func (c *client) close() {

	if c.outputDestination != nil && !c.isOutputStd() {
		c.outputDestination.Close()
	}
	if c.conn != nil {
		c.conn.Close()
	}
}
